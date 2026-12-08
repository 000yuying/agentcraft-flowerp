package localport

import (
	_ "embed"
	"strconv"
	"strings"

	"go.laravel.com/config"
)

//go:embed default.txt
var defaultText string

func Default() int {
	port, err := strconv.Atoi(strings.TrimSpace(defaultText))
	if err != nil {
		panic(err)
	}
	return port
}

func Configure(cfg *config.Config, env *config.Env) {
	port := env.Int("APP_PORT", Default())
	if port < 1 || port > 65533 {
		panic("APP_PORT 必須介於 1 與 65533")
	}
	cfg.Server.Port = port
	if cfg.App.Env != config.Production {
		cfg.Server.Host = "127.0.0.1"
		cfg.App.URL = "http://127.0.0.1:" + strconv.Itoa(port)
	}
}
