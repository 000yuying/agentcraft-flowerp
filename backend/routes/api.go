package routes

import (
	"app/handlers/dashboard"
	"app/handlers/demo"
	"app/handlers/inventory"
	"app/handlers/orderreceipts"
	"app/handlers/receiptorders"
	"app/handlers/sessions"
	"app/handlers/stocktakeapprovals"
	"app/handlers/stocktakecounts"
	"app/handlers/stocktakerejections"
	"app/handlers/stocktakes"
	"app/handlers/stocktakesubmissions"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Middleware(auth.Via(inventory.User)).Get("/inventory-overview", inventory.Overview)
	route.Get("/demo", demo.Show)
	route.Post("/session", sessions.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("inventory-login"))
	route.Middleware(auth.Via(inventory.User)).Delete("/session", sessions.Destroy)
	route.Middleware(auth.Via(inventory.User)).Get("/products", inventory.Products)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/receipts", inventory.Store)
	route.Middleware(auth.Via(inventory.User)).Get("/dashboard", dashboard.Index)
	route.Middleware(auth.Via(inventory.User)).Get("/suppliers", receiptorders.Suppliers)
	route.Middleware(auth.Via(inventory.User)).Get("/storage-locations", receiptorders.Locations)
	route.Middleware(auth.Via(inventory.User)).Get("/receipt-orders", receiptorders.Index)
	route.Middleware(auth.Via(inventory.User)).Get("/receipt-orders/lookup", receiptorders.Lookup)
	route.Middleware(auth.Via(inventory.User)).Get("/receipt-orders/{id}", receiptorders.Show)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/receipt-orders", receiptorders.Store)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/receipt-orders/{id}/receive", orderreceipts.Store)
	route.Middleware(auth.Via(inventory.User)).Get("/stocktakes", stocktakes.Index)
	route.Middleware(auth.Via(inventory.User)).Get("/stocktakes/{id}", stocktakes.Show)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/stocktakes", stocktakes.Store)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Put("/stocktakes/{id}/lines/{line}", stocktakecounts.Update)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/stocktakes/{id}/submission", stocktakesubmissions.Store)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/stocktakes/{id}/approval", stocktakeapprovals.Store)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/stocktakes/{id}/rejection", stocktakerejections.Store)
}

// WritesPerIPPerMinute 限制每個訪客 IP 的登入後寫入次數。框架對已登入者依 user ID 計數，
// 示範站共用帳號時會變成所有訪客共用額度，因此改以解析後的真實 IP 為 key。
const WritesPerIPPerMinute = 60

func writesPerIP(r *web.Request, next web.Next) *web.Response {
	return middleware.ThrottlePerMinute(WritesPerIPPerMinute).WithBucket("inventory-writes").WithKey("ip:"+r.IP()).Handle(r, next)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
