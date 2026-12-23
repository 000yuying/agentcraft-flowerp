package routes

import (
	"app/handlers/dashboard"
	"app/handlers/demo"
	"app/handlers/inventory"
	"app/handlers/orderreceipts"
	"app/handlers/purchaseorderapprovals"
	"app/handlers/purchaseorderrejections"
	"app/handlers/purchaseorders"
	"app/handlers/purchaseordersubmissions"
	"app/handlers/receiptbatches"
	"app/handlers/receiptorders"
	"app/handlers/sessions"
	"app/handlers/similarsuppliers"
	"app/handlers/suppliers"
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
	route.Middleware(auth.Via(inventory.User)).Get("/suppliers", suppliers.Index)
	route.Middleware(auth.Via(inventory.User)).Get("/suppliers/similar", similarsuppliers.Index)
	route.Middleware(auth.Via(inventory.User)).Get("/suppliers/{id}", suppliers.Show)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/suppliers", suppliers.Store)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Put("/suppliers/{id}", suppliers.Update)
	route.Middleware(auth.Via(inventory.User)).Get("/storage-locations", receiptorders.Locations)
	route.Middleware(auth.Via(inventory.User)).Get("/receipt-orders", receiptorders.Index)
	route.Middleware(auth.Via(inventory.User)).Get("/receipt-orders/lookup", receiptorders.Lookup)
	route.Middleware(auth.Via(inventory.User)).Get("/receipt-orders/{id}", receiptorders.Show)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/receipt-orders", receiptorders.Store)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/receipt-orders/{id}/receive", orderreceipts.Store)
	route.Middleware(auth.Via(inventory.User)).Get("/purchase-orders", purchaseorders.Index)
	route.Middleware(auth.Via(inventory.User)).Get("/purchase-orders/{id}", purchaseorders.Show)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/purchase-orders", purchaseorders.Store)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Put("/purchase-orders/{id}", purchaseorders.Update)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/purchase-orders/{id}/submission", purchaseordersubmissions.Store)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/purchase-orders/{id}/approval", purchaseorderapprovals.Store)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/purchase-orders/{id}/rejection", purchaseorderrejections.Store)
	route.Middleware(auth.Via(inventory.User)).Get("/receipt-orders/{id}/batches", receiptbatches.Index)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP)).Post("/receipt-orders/{id}/batches", receiptbatches.Store)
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
