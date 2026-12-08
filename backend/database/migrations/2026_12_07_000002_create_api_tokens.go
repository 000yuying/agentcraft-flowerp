package migrations

import (
	"context"
	"go.laravel.com/db"
)

func createAPITokens(ctx context.Context) error {
	for _, statement := range []string{
		`create table api_tokens (token_hash varchar(64) primary key, user_id bigint not null references users(id) on delete cascade, expires_at timestamptz not null)`,
		`create index api_tokens_user on api_tokens(user_id)`,
		`insert into api_tokens(token_hash,user_id,expires_at) select api_token_hash,id,api_token_expires_at from users where api_token_hash is not null and api_token_expires_at is not null`,
		`update users set api_token_hash=null,api_token_expires_at=null`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
