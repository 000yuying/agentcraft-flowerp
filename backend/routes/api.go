package routes

import (
	"app/handlers/dashboard"
	"app/handlers/inventory"
	"app/handlers/orderreceipts"
	"app/handlers/receiptorders"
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
	route.Middleware(auth.Via(inventory.User)).Get("/dashboard", dashboard.Index)
	route.Middleware(auth.Via(inventory.User)).Get("/suppliers", receiptorders.Suppliers)
	route.Middleware(auth.Via(inventory.User)).Get("/storage-locations", receiptorders.Locations)
	route.Middleware(auth.Via(inventory.User)).Get("/receipt-orders", receiptorders.Index)
	route.Middleware(auth.Via(inventory.User)).Get("/receipt-orders/lookup", receiptorders.Lookup)
	route.Middleware(auth.Via(inventory.User)).Get("/receipt-orders/{id}", receiptorders.Show)
	route.Middleware(auth.Via(inventory.User)).Post("/receipt-orders", receiptorders.Store)
	route.Middleware(auth.Via(inventory.User)).Post("/receipt-orders/{id}/receive", orderreceipts.Store)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
