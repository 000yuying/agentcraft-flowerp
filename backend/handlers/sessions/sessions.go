package sessions

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"app/models"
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
	if len(users) != 1 || !hash.Check(form.Password, users[0].Password) {
		return web.Abortf(401, "invalid_credentials")
	}
	tokenBytes := make([]byte, 32)
	if _, err = rand.Read(tokenBytes); err != nil {
		return web.Fail(err)
	}
	token := hex.EncodeToString(tokenBytes)
	sum := sha256.Sum256([]byte(token))
	expires := date.Now(r).Add(Lifetime)
	if _, err = db.Exec(r, "update users set api_token_hash=?,api_token_expires_at=? where id=?", hex.EncodeToString(sum[:]), expires, users[0].ID); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"token": token, "expires_at": expires, "user": map[string]any{"id": users[0].ID, "name": users[0].Name, "role": users[0].InventoryRole}}).WithHeader("Cache-Control", "no-store")
}
func Destroy(r *web.Request) *web.Response {
	sum := sha256.Sum256([]byte(r.BearerToken()))
	if _, err := db.Exec(r, "update users set api_token_hash=null,api_token_expires_at=null where id=? and api_token_hash=?", models.CurrentUser(r).ID, hex.EncodeToString(sum[:])); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]bool{"logged_out": true}).WithHeader("Cache-Control", "no-store")
}
