package commands

import (
	"app/services"
	"go.laravel.com/config"
	"testing"
)

func TestDemoDatabaseGuard(t *testing.T) {
	t.Setenv("APP_ENV", "testing")
	for _, tc := range []struct {
		name, env, target, writer string
		demoMode, allowed         bool
	}{
		{"本機", "local", "postgres://user@127.0.0.1/app", "", false, true},
		{"IPv6", "local", "postgres://user@[::1]/app", "", false, true},
		{"遠端示範", "staging", "postgres://user@db/flowerp_demo", "", false, true},
		{"遠端測試", "testing", "postgres://user@db/flowerp_test", "", false, true},
		{"正式環境", "production", "postgres://user@localhost/flowerp_demo", "", false, false},
		{"正式環境示範模式", "production", "postgres://user@db/flowerp_demo", "", true, true},
		{"正式環境示範模式本機一般庫", "production", "postgres://user@localhost/flowerp", "", true, false},
		{"正式環境示範模式測試庫", "production", "postgres://user@db/flowerp_test", "", true, false},
		{"正式環境示範模式寫入庫", "production", "postgres://user@db/flowerp_demo", "postgres://user@db/flowerp", true, false},
		{"遠端一般庫", "local", "postgres://user@db/flowerp", "", false, false},
		{"示範模式不放寬一般庫", "local", "postgres://user@db/flowerp", "", true, false},
		{"名稱非獨立段落", "local", "postgres://user@db/contest", "", false, false},
		{"主機覆寫", "local", "postgres://user@localhost/app?host=remote", "", false, false},
		{"資料庫覆寫", "local", "postgres://user@db/flowerp_test?dbname=live", "", false, false},
		{"寫入庫", "local", "postgres://user@localhost/app", "postgres://user@db/live", false, false},
		{"空值", "local", "", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.App.Env = config.Environment(tc.env)
			cfg.Database.URL, cfg.Database.WriteURL = tc.target, tc.writer
			if got := validateDemoDatabase(cfg, tc.demoMode) == nil; got != tc.allowed {
				t.Fatalf("允許結果 = %v", got)
			}
			cfg.Database.Default = "named"
			cfg.Database.Connections = map[string]config.Connection{"named": cfg.Database.Connection}
			if got := validateDemoDatabase(cfg, tc.demoMode) == nil; got != tc.allowed {
				t.Fatalf("命名連線允許結果 = %v", got)
			}
		})
	}
}

func TestDemoResetGuard(t *testing.T) {
	for _, tc := range []struct {
		name, target string
		demoMode     bool
		password     string
		allowed      bool
	}{
		{"全部符合", "postgres://user@db/flowerp_demo", true, "synthetic-pass-123", true},
		{"未開示範模式", "postgres://user@db/flowerp_demo", false, "synthetic-pass-123", false},
		{"本機一般庫", "postgres://user@localhost/flowerp", true, "synthetic-pass-123", false},
		{"測試庫不算示範庫", "postgres://user@db/flowerp_test", true, "synthetic-pass-123", false},
		{"名稱非獨立段落", "postgres://user@db/flowerpdemo", true, "synthetic-pass-123", false},
		{"缺密碼", "postgres://user@db/flowerp_demo", true, "", false},
		{"密碼過短", "postgres://user@db/flowerp_demo", true, "short", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.App.Env = config.Production
			cfg.Database.URL = tc.target
			if got := validateDemoReset(cfg, demoSettings(tc.demoMode, tc.password)) == nil; got != tc.allowed {
				t.Fatalf("允許結果 = %v", got)
			}
		})
	}
}

func demoSettings(enabled bool, password string) services.Demo {
	return services.Demo{Enabled: enabled, Password: password, ResetMinutes: 60}
}
