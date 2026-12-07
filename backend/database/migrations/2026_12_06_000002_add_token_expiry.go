package migrations

import (
	"context"
	"go.laravel.com/db"
)

func addTokenExpiry(ctx context.Context) error {
	_, err := db.Exec(ctx, "alter table users add column api_token_expires_at timestamptz")
	return err
}
