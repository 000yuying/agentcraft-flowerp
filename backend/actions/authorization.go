package actions

import (
	"context"

	"app/support/permissions"
	"go.laravel.com/db"
)

// currentRole 讀取資料庫目前的職位；帳號不存在、已停用或職位未知時回傳沒有任何權限的空職位。
func currentRole(ctx context.Context, actor int64) (permissions.Role, error) {
	users, err := db.Select[struct{ Role string }](ctx, "select inventory_role as role from users where id=? and disabled_at is null", actor)
	if err != nil || len(users) == 0 {
		return permissions.Role{}, err
	}
	role, _ := permissions.Find(users[0].Role)
	return role, nil
}

// Allowed 以資料庫目前的職位與帳號狀態判斷權限；帳號不存在或已停用一律拒絕。
func Allowed(ctx context.Context, actor int64, feature permissions.Feature, action permissions.Action) (bool, error) {
	role, err := currentRole(ctx, actor)
	return permissions.Allows(role.Key, feature, action), err
}

// requirePermission 供寫入動作在交易內再次確認；沒有權限時回傳 denied。
func requirePermission(ctx context.Context, actor int64, feature permissions.Feature, action permissions.Action, denied error) error {
	allowed, err := Allowed(ctx, actor, feature, action)
	if err != nil {
		return err
	}
	if !allowed {
		return denied
	}
	return nil
}
