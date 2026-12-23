package commands

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"slices"
	"strings"

	"app/services"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
)

type SeedInventoryAccounts struct{}

func (*SeedInventoryAccounts) Name() string { return "inventory:seed-accounts" }
func (*SeedInventoryAccounts) Description() string {
	return "建立或更新各職位的示範帳號；密碼僅讀取 FLOWERP_DEMO_PASSWORD"
}
func (*SeedInventoryAccounts) Run(ctx context.Context, c *console.Console) error {
	if err := validateDemoDatabase(config.From(ctx), services.From(ctx).Demo.Enabled); err != nil {
		return err
	}
	// 指令每次執行都是新程序；直接讀程序環境（框架指令啟動時已匯出 .env），與 ERP-S009 行為一致。
	password := os.Getenv("FLOWERP_DEMO_PASSWORD")
	if err := services.ValidateDemoPassword(password); err != nil {
		return err
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return errors.New("示範帳號密碼雜湊失敗")
	}
	err = db.Transaction(ctx, func(ctx context.Context) error { return upsertDemoAccounts(ctx, hashed) })
	if err != nil {
		return errors.New("示範帳號交易失敗；未完成更新")
	}
	accounts := make([]string, len(services.DemoAccounts))
	for i, account := range services.DemoAccounts {
		accounts[i] = account.Email() + "（" + account.Name + "）"
	}
	c.Line(strings.Join(accounts, "、") + "已備妥；既有職位與密碼已更新。")
	return nil
}

func upsertDemoAccounts(ctx context.Context, hashed string) error {
	for _, account := range services.DemoAccounts {
		_, err := db.Exec(ctx, "insert into users(name,email,password,inventory_role,created_at,updated_at) values (?,?,?,?,current_timestamp,current_timestamp) on conflict(email) do update set name=excluded.name,password=excluded.password,inventory_role=excluded.inventory_role,disabled_at=null,updated_at=current_timestamp", account.Name, account.Email(), hashed, account.Role)
		if err != nil {
			return errors.New("示範帳號寫入失敗；本次變更已回滾")
		}
	}
	return nil
}

// validateDemoDatabase 是 seed 指令的防護：production 只在明確開啟示範模式時放行，
// 且此時資料庫名稱必須含獨立 demo 段落；未開示範模式時維持原規則。
func validateDemoDatabase(cfg *config.Config, demoMode bool) error {
	production := strings.EqualFold(strings.TrimSpace(string(cfg.App.Env)), "production") || strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production")
	if production && !demoMode {
		return errors.New("正式環境禁止建立示範帳號；公開示範站須設定 FLOWERP_DEMO_MODE=true")
	}
	name, host, err := demoDatabaseTarget(cfg)
	if err != nil {
		return err
	}
	if production {
		if hasNameSegment(name, "demo") {
			return nil
		}
		return errors.New("示範模式的正式環境僅允許名稱含獨立 demo 段落的資料庫（例如 flowerp_demo）")
	}
	ip := net.ParseIP(host)
	if host == "localhost" || (ip != nil && ip.IsLoopback()) {
		return nil
	}
	if hasNameSegment(name, "demo", "test", "testing", "e2e") {
		return nil
	}
	return errors.New("僅允許本機或名稱含獨立 demo／test／testing／e2e 段落的資料庫")
}

// demoDatabaseTarget 回傳實際寫入資料庫（預設命名連線、WriteURL 優先）的名稱與主機。
func demoDatabaseTarget(cfg *config.Config) (name, host string, err error) {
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
		return "", "", errors.New("示範帳號僅允許明確指定主機與資料庫的 PostgreSQL URL")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", "", errors.New("示範資料庫 URL 查詢設定無效")
	}
	for key := range query {
		if key != "sslmode" {
			return "", "", errors.New("示範資料庫 URL 僅允許 sslmode 查詢設定，避免覆寫連線目標")
		}
	}
	name = strings.TrimPrefix(u.Path, "/")
	if name == "" || strings.Contains(name, "/") {
		return "", "", errors.New("請明確指定示範資料庫名稱")
	}
	return name, u.Hostname(), nil
}

func hasNameSegment(name string, allowed ...string) bool {
	for _, part := range strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return r == '_' || r == '-' }) {
		if slices.Contains(allowed, part) {
			return true
		}
	}
	return false
}
