package bootstrap

import (
	"errors"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/localport"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	// Configure 先於 Middleware 執行；以區域變數傳遞，避免平行測試共用套件層級狀態。
	var proxies []string
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			localport.Configure(cfg, env)
			proxies = trustedProxies(env)
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = proxies
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// trustedProxies 讀取 TRUSTED_PROXIES（逗號分隔 IP／CIDR）；未設定時不信任任何 proxy。
// 不接受 "*"：框架的 "*" 會信任任何直接連線者，示範站應明列 cloudflared 所在網段。
func trustedProxies(env *config.Env) []string {
	return env.Value("TRUSTED_PROXIES", nil, func(value string) ([]string, error) {
		var list []string
		for item := range strings.SplitSeq(value, ",") {
			if item = strings.TrimSpace(item); item == "" {
				continue
			}
			if item == "*" {
				return nil, errors.New("must list IP addresses or CIDR networks; \"*\" isn't allowed")
			}
			if _, err := web.ParseProxies(item); err != nil {
				return nil, errors.New("must be comma-separated IP addresses or CIDR networks, such as 172.16.0.0/12")
			}
			list = append(list, item)
		}
		return list, nil
	})
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
