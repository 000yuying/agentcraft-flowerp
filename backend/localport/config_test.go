package localport

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"go.laravel.com/config"
)

func TestLocalPort(t *testing.T) {
	for _, value := range []string{"", "9230"} {
		t.Run("APP_PORT="+value, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.App.Env = config.Local
			cfg.App.URL = "http://localhost:99"
			env := config.NewEnv(map[string]string{"APP_PORT": value})
			Configure(cfg, env)
			want := Default()
			if value != "" {
				want = 9230
			}
			if cfg.Server.Port != want || cfg.Server.Host != "127.0.0.1" || cfg.App.URL != "http://127.0.0.1:"+strconv.Itoa(want) {
				t.Fatalf("衍生設定錯誤：%+v %+v", cfg.Server, cfg.App)
			}
		})
	}
}

func TestEnvironmentOverridesFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_PORT=9230\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_PORT", "9240")
	cfg := &config.Config{}
	Configure(cfg, config.ReadEnv(dir))
	if cfg.Server.Port != 9240 {
		t.Fatal(cfg.Server.Port)
	}
	if err := os.Unsetenv("APP_PORT"); err != nil {
		t.Fatal(err)
	}
	Configure(cfg, config.ReadEnv(dir))
	if cfg.Server.Port != 9230 {
		t.Fatal(cfg.Server.Port)
	}
	Configure(cfg, config.ReadEnv(t.TempDir()))
	if cfg.Server.Port != Default() {
		t.Fatal(cfg.Server.Port)
	}
}

func TestProductionURLIsPreserved(t *testing.T) {
	cfg := &config.Config{}
	cfg.App.Env = config.Production
	cfg.App.URL = "https://erp.example.invalid"
	Configure(cfg, config.NewEnv(nil))
	if cfg.App.URL != "https://erp.example.invalid" {
		t.Fatal(cfg.App.URL)
	}
}

func TestInvalidPort(t *testing.T) {
	for _, value := range []string{"0", "65534", "-1"} {
		t.Run(value, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("應拒絕無效埠號")
				}
			}()
			Configure(&config.Config{}, config.NewEnv(map[string]string{"APP_PORT": value}))
		})
	}
}
