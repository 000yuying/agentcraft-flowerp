package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	APITokenExpiresAt *time.Time `json:"-" db:"api_token_expires_at"`
	APITokenHash      *string    `json:"-" db:"api_token_hash"`
	InventoryRole     string     `json:"inventory_role" db:",default"`
	// nil 代表沒有採購核准權限。
	PurchaseApprovalLimit *int64     `json:"-"`
	ID                    int64      `json:"id"`
	Name                  string     `json:"name"`
	Email                 string     `json:"email"`
	EmailVerifiedAt       *time.Time `json:"email_verified_at"`
	Password              string     `json:"-"`
	RememberToken         *string    `json:"-"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
