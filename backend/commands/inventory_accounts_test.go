package commands

import (
	"go.laravel.com/config"
	"testing"
)

func TestDemoDatabaseGuard(t *testing.T) {
	t.Setenv("APP_ENV", "testing")
	for _, tc := range []struct {
		name, env, target, writer string
		allowed                   bool
	}{
		{"本機", "local", "postgres://user@127.0.0.1/app", "", true},
		{"IPv6", "local", "postgres://user@[::1]/app", "", true},
		{"遠端示範", "staging", "postgres://user@db/flowerp_demo", "", true},
		{"遠端測試", "testing", "postgres://user@db/flowerp_test", "", true},
		{"正式環境", "production", "postgres://user@localhost/flowerp_demo", "", false},
		{"遠端一般庫", "local", "postgres://user@db/flowerp", "", false},
		{"名稱非獨立段落", "local", "postgres://user@db/contest", "", false},
		{"主機覆寫", "local", "postgres://user@localhost/app?host=remote", "", false},
		{"資料庫覆寫", "local", "postgres://user@db/flowerp_test?dbname=live", "", false},
		{"寫入庫", "local", "postgres://user@localhost/app", "postgres://user@db/live", false},
		{"空值", "local", "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.App.Env = config.Environment(tc.env)
			cfg.Database.URL, cfg.Database.WriteURL = tc.target, tc.writer
			if got := validateDemoDatabase(cfg) == nil; got != tc.allowed {
				t.Fatalf("允許結果 = %v", got)
			}
			cfg.Database.Default = "named"
			cfg.Database.Connections = map[string]config.Connection{"named": cfg.Database.Connection}
			if got := validateDemoDatabase(cfg) == nil; got != tc.allowed {
				t.Fatalf("命名連線允許結果 = %v", got)
			}
		})
	}
}
