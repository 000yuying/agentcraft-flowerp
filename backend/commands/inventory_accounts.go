package commands

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"unicode/utf8"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
)

type SeedInventoryAccounts struct{}

func (*SeedInventoryAccounts) Name() string { return "inventory:seed-accounts" }
func (*SeedInventoryAccounts) Description() string {
	return "建立或更新示範入庫員與檢視者；密碼僅讀取 FLOWERP_DEMO_PASSWORD"
}
func (*SeedInventoryAccounts) Run(ctx context.Context, c *console.Console) error {
	if err := validateDemoDatabase(config.From(ctx)); err != nil {
		return err
	}
	password := os.Getenv("FLOWERP_DEMO_PASSWORD")
	if strings.TrimSpace(password) == "" {
		return errors.New("請先設定環境變數 FLOWERP_DEMO_PASSWORD；不接受密碼參數")
	}
	if !utf8.ValidString(password) || utf8.RuneCountInString(password) < 12 || len(password) > 72 {
		return errors.New("FLOWERP_DEMO_PASSWORD 須至少 12 個字元、最多 72 位元組")
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return errors.New("示範帳號密碼雜湊失敗")
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, account := range []struct{ role, name string }{{"operator", "入庫員"}, {"viewer", "檢視者"}} {
			_, err := db.Exec(ctx, "insert into users(name,email,password,inventory_role,created_at,updated_at) values (?,?,?,?,current_timestamp,current_timestamp) on conflict(email) do update set name=excluded.name,password=excluded.password,inventory_role=excluded.inventory_role,updated_at=current_timestamp", account.name, account.role+"@test.com", hashed, account.role)
			if err != nil {
				return errors.New("示範帳號寫入失敗；本次變更已回滾")
			}
		}
		return nil
	})
	if err != nil {
		return errors.New("示範帳號交易失敗；未完成更新")
	}
	c.Line("operator@test.com（入庫員）、viewer@test.com（檢視者）已備妥；既有角色與密碼已更新。")
	return nil
}

func validateDemoDatabase(cfg *config.Config) error {
	if strings.EqualFold(strings.TrimSpace(string(cfg.App.Env)), "production") || strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		return errors.New("正式環境禁止建立示範帳號")
	}
	connection := cfg.Database.Connection
	if cfg.Database.Default != "" {
		connection = cfg.Database.Connections[cfg.Database.Default]
	}
	target := connection.URL
	if connection.WriteURL != "" {
		target = connection.WriteURL
	}
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" || u.Fragment != "" {
		return errors.New("示範帳號僅允許明確指定主機與資料庫的 PostgreSQL URL")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return errors.New("示範資料庫 URL 查詢設定無效")
	}
	for key := range query {
		if key != "sslmode" {
			return errors.New("示範資料庫 URL 僅允許 sslmode 查詢設定，避免覆寫連線目標")
		}
	}
	name := strings.TrimPrefix(u.Path, "/")
	if name == "" || strings.Contains(name, "/") {
		return errors.New("請明確指定示範資料庫名稱")
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	if host == "localhost" || (ip != nil && ip.IsLoopback()) {
		return nil
	}
	for _, part := range strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return r == '_' || r == '-' }) {
		if part == "demo" || part == "test" || part == "testing" || part == "e2e" {
			return nil
		}
	}
	return errors.New("僅允許本機或名稱含獨立 demo／test／testing／e2e 段落的資料庫")
}
