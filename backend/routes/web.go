package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apidocs"
	"app/handlers/inventory"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", inventory.Index)
	if cfg.App.Env != config.Production {
		route.Get("/docs", apidocs.Index)
		route.Get("/docs/openapi.json", apidocs.Show)
		route.Get("/docs/assets/{asset}", apidocs.Asset)
	}
	route.Get("/inventory", inventory.Index)
	route.Get("/inventory/assets/{asset}", inventory.Asset)
	route.Get("/inventory/products/{photo}", inventory.ProductPhoto)

	route.Fallback(func(*web.Request) *web.Response {
		return web.HTML(`<!doctype html><html lang="zh-Hant"><meta charset="utf-8"><title>404 找不到頁面 · FlowERP</title><main><h1>404 找不到頁面</h1><p>此網址不存在，請確認網址或返回首頁。</p><a href="/">回首頁</a></main></html>`).WithStatus(404)
	})
}
