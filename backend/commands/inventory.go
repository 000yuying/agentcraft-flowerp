package commands

import (
	"context"
	"errors"
	"flag"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"io"
	"net/mail"
	"os"
	"strings"
	"unicode/utf8"
)

type CreateInventoryUser struct {
	email         string
	role          string
	passwordStdin bool
}

func (p *CreateInventoryUser) Flags(flags *flag.FlagSet) {
	flags.StringVar(&p.email, "email", "", "帳號電子郵件")
	flags.StringVar(&p.role, "role", "", "operator 或 viewer")
	flags.BoolVar(&p.passwordStdin, "password-stdin", false, "從標準輸入讀取密碼，避免出現在指令參數")
}

func (*CreateInventoryUser) Name() string { return "inventory:create-user" }
func (*CreateInventoryUser) Description() string {
	return "建立入庫帳號；不提供預設密碼或覆寫既有使用者"
}
func (p *CreateInventoryUser) Run(ctx context.Context, c *console.Console) error {
	email := p.email
	var err error
	if email == "" {
		email, err = c.Ask(ctx, "電子郵件")
	}
	if err != nil {
		return err
	}
	email = strings.TrimSpace(email)
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return errors.New("請輸入有效電子郵件")
	}
	role := p.role
	if role == "" {
		role, err = c.Ask(ctx, "角色（operator 入庫員／viewer 檢視者）")
	}
	if err != nil {
		return err
	}
	if role != "operator" && role != "viewer" {
		return errors.New("角色必須為 operator 或 viewer")
	}
	var password string
	if p.passwordStdin {
		var value []byte
		value, err = io.ReadAll(io.LimitReader(os.Stdin, 75))
		password = strings.TrimSuffix(strings.TrimSuffix(string(value), "\n"), "\r")
	} else {
		password, err = c.Secret(ctx, "密碼（至少 12 個字元，最多 72 位元組）")
	}
	if err != nil {
		return err
	}
	if !utf8.ValidString(password) || utf8.RuneCountInString(password) < 12 || len(password) > 72 {
		return errors.New("密碼長度不符規則")
	}
	confirmation := password
	if !p.passwordStdin {
		confirmation, err = c.Secret(ctx, "再次輸入密碼")
	}
	if err != nil {
		return err
	}
	if password != confirmation {
		return errors.New("兩次密碼不一致")
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	result, err := db.Exec(ctx, "insert into users(name,email,password,inventory_role,created_at,updated_at) values (?,?,?,?,current_timestamp,current_timestamp) on conflict(email) do nothing", email, email, hashed, role)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.New("帳號已存在；未覆寫密碼或權限")
	}
	c.Line("帳號已建立；請在入庫畫面登入。")
	return nil
}

type SeedInventoryDemo struct{ yes bool }

func (p *SeedInventoryDemo) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&p.yes, "yes", false, "已確認新增合成商品")
}

func (*SeedInventoryDemo) Name() string { return "inventory:seed-demo" }
func (*SeedInventoryDemo) Description() string {
	return "新增合成示範商品，保留既有庫存與入庫紀錄"
}
func (p *SeedInventoryDemo) Run(ctx context.Context, c *console.Console) error {
	confirmed := p.yes
	var err error
	if !confirmed {
		confirmed, err = c.Confirm(ctx, "確認在目前資料庫新增合成示範商品？", false)
	}
	if err != nil {
		return err
	}
	if !confirmed {
		return nil
	}
	_, err = db.Exec(ctx, "insert into products(sku,name,stock) values ('DEMO-ERP-S003-A','合成示範商品 A',0),('DEMO-ERP-S003-B','合成示範商品 B',0) on conflict(sku) do nothing")
	if err != nil {
		return err
	}
	c.Line("示範商品已備妥；既有商品庫存未重設。")
	return nil
}
