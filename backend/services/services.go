package services

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"app/support/permissions"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Demo Demo
}

// Demo 是公開示範站設定；只在 FLOWERP_DEMO_MODE 明確開啟時生效。
type Demo struct {
	Enabled      bool
	Password     string
	ResetMinutes int
}

// New 讀取示範站設定；空字串視同未設定，讓 Compose 以空值傳遞時不會擋下啟動。
func New(env *config.Env, app *laravel.App) Services {
	enabled := false
	if value, _ := env.Lookup("FLOWERP_DEMO_MODE"); strings.TrimSpace(value) != "" {
		enabled = env.Bool("FLOWERP_DEMO_MODE", false)
	}
	minutes := 60
	if value, _ := env.Lookup("FLOWERP_DEMO_RESET_MINUTES"); strings.TrimSpace(value) != "" {
		minutes = env.Value("FLOWERP_DEMO_RESET_MINUTES", 60, func(value string) (int, error) {
			minutes, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil || minutes < 1 || minutes > 1440 {
				return 0, errors.New("isn't a whole number of minutes from 1 to 1440")
			}
			return minutes, nil
		})
	}
	return Services{Demo: Demo{Enabled: enabled, Password: env.String("FLOWERP_DEMO_PASSWORD", ""), ResetMinutes: minutes}}
}

// DemoAccount 是示範帳號；Email 使用保留測試網域，與 inventory:seed-accounts 相同。
type DemoAccount struct{ Role, Name string }

func (a DemoAccount) Email() string { return a.Role + "@test.com" }

// DemoAccounts 每個職位各一個示範帳號，跟著職位定義走。
var DemoAccounts = demoAccounts()

func demoAccounts() []DemoAccount {
	accounts := make([]DemoAccount, len(permissions.Roles))
	for i, role := range permissions.Roles {
		accounts[i] = DemoAccount{role.Key, role.Name}
	}
	return accounts
}

// ProtectedEmails 回傳公開示範站不可調整的帳號；避免任一訪客停用共用帳號，讓其他人在下次重置前都無法登入。
func (d Demo) ProtectedEmails() []string {
	if !d.Enabled {
		return nil
	}
	emails := make([]string, len(DemoAccounts))
	for i, account := range DemoAccounts {
		emails[i] = account.Email()
	}
	return emails
}

// PasswordError 檢查示範密碼；錯誤訊息不含密碼內容。
func (d Demo) PasswordError() error { return ValidateDemoPassword(d.Password) }

func ValidateDemoPassword(password string) error {
	if strings.TrimSpace(password) == "" {
		return errors.New("請先設定環境變數 FLOWERP_DEMO_PASSWORD；不接受密碼參數")
	}
	if !utf8.ValidString(password) || utf8.RuneCountInString(password) < 12 || len(password) > 72 {
		return errors.New("FLOWERP_DEMO_PASSWORD 須至少 12 個字元、最多 72 位元組")
	}
	return nil
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
