package routes

import (
	"app/handlers/inventory"
	"app/handlers/sessions"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/session", sessions.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("inventory-login"))
	route.Middleware(auth.Via(inventory.User)).Delete("/session", sessions.Destroy)
	route.Middleware(auth.Via(inventory.User)).Get("/products", inventory.Products)
	route.Middleware(auth.Via(inventory.User)).Post("/receipts", inventory.Store)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
