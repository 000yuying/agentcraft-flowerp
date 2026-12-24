package sessions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"app/models"
	"app/support/permissions"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const Lifetime = time.Hour

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Credentials) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)), rule.Field(&f.Password, rule.Required, rule.Max(1024)))
}
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}
	users, err := db.Select[models.User](r, "select * from users where email=?", form.Email)
	if err != nil {
		return web.Fail(err)
	}
	if len(users) != 1 || !hash.Check(form.Password, users[0].Password) || users[0].DisabledAt != nil {
		return web.Abortf(401, "invalid_credentials")
	}
	tokenBytes := make([]byte, 32)
	if _, err = rand.Read(tokenBytes); err != nil {
		return web.Fail(err)
	}
	token := hex.EncodeToString(tokenBytes)
	sum := sha256.Sum256([]byte(token))
	expires := date.Now(r).Add(Lifetime)
	issued, err := storeToken(r, users[0].ID, hex.EncodeToString(sum[:]), expires)
	if err != nil {
		return web.Fail(err)
	}
	if !issued {
		return web.Abortf(401, "invalid_credentials")
	}
	return web.JSON(map[string]any{"token": token, "expires_at": expires, "user": map[string]any{"id": users[0].ID, "name": users[0].Name, "role": users[0].InventoryRole}}).WithHeader("Cache-Control", "no-store")
}

// storeToken 鎖住帳號列、確認仍啟用後才寫入 Token；帳號已停用或不存在時回傳 false。
// 密碼比對較慢，須在呼叫前完成，不可放進這個持有鎖的交易。
func storeToken(ctx context.Context, userID int64, tokenHash string, expires time.Time) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		// 先取得 api_tokens 的寫入鎖再碰 users，與示範重置的上鎖順序一致，否則會互相等待。
		if _, err := db.Exec(ctx, "lock table api_tokens in row exclusive mode"); err != nil {
			return false, err
		}
		// 共享鎖會與停用互斥，但同一帳號的多個登入不必互等。
		active, err := db.Select[struct{ ID int64 }](ctx, "select id from users where id=? and disabled_at is null for share", userID)
		if err != nil || len(active) == 0 {
			return false, err
		}
		_, err = db.Exec(ctx, "insert into api_tokens(token_hash,expires_at,user_id) values (?,?,?)", tokenHash, expires, userID)
		return err == nil, err
	})
}

// Show 回傳目前登入者與權限；資料來自本次請求剛讀出的帳號，不是登入當時的職位。
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	role, _ := permissions.Find(user.InventoryRole)
	return web.JSON(map[string]any{"data": map[string]any{
		"user":        map[string]any{"id": user.ID, "name": user.Name, "role": user.InventoryRole, "role_name": role.Name},
		"permissions": role.Permissions(),
	}}).WithHeader("Cache-Control", "no-store")
}
func Destroy(r *web.Request) *web.Response {
	sum := sha256.Sum256([]byte(r.BearerToken()))
	if _, err := db.Exec(r, "delete from api_tokens where user_id=? and token_hash=?", models.CurrentUser(r).ID, hex.EncodeToString(sum[:])); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]bool{"logged_out": true}).WithHeader("Cache-Control", "no-store")
}
