package migrations

import (
	"context"

	"go.laravel.com/db"
)

// dropPersonalApprovers 移除逐一帳號設定的採購核准上限，改由職位權限決定。
// 系統從未提供寫入這項設定的方式，因此不自動換成職位，避免有人意外取得倉管主任的全部權限。
func dropPersonalApprovers(ctx context.Context) error {
	for _, statement := range []string{
		`alter table users drop column purchase_approval_limit`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
