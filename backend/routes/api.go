package routes

import (
	"app/actions"
	"app/handlers/dashboard"
	"app/handlers/demo"
	"app/handlers/inventory"
	"app/handlers/memberroles"
	"app/handlers/members"
	"app/handlers/memberstatuses"
	"app/handlers/orderreceipts"
	"app/handlers/receiptorders"
	"app/handlers/roles"
	"app/handlers/sessions"
	"app/models"
	"app/support/permissions"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// API 的每條路由都要用 can 宣告權限；漏掉時 TestEveryAPIEnforcesDeclaredPermission 會失敗。
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Middleware(auth.Via(inventory.User), can(permissions.Inventory, permissions.View)).Get("/inventory-overview", inventory.Overview)
	route.Get("/demo", demo.Show)
	route.Post("/session", sessions.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("inventory-login"))
	route.Middleware(auth.Via(inventory.User)).Get("/session", sessions.Show)
	route.Middleware(auth.Via(inventory.User)).Delete("/session", sessions.Destroy)
	route.Middleware(auth.Via(inventory.User), can(permissions.Inventory, permissions.View)).Get("/products", inventory.Products)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP), can(permissions.Receipts, permissions.Edit)).Post("/receipts", inventory.Store)
	route.Middleware(auth.Via(inventory.User), can(permissions.Dashboard, permissions.View)).Get("/dashboard", dashboard.Index)
	route.Middleware(auth.Via(inventory.User), can(permissions.Suppliers, permissions.View)).Get("/suppliers", receiptorders.Suppliers)
	route.Middleware(auth.Via(inventory.User), can(permissions.Inventory, permissions.View)).Get("/storage-locations", receiptorders.Locations)
	route.Middleware(auth.Via(inventory.User), can(permissions.Receipts, permissions.View)).Get("/receipt-orders", receiptorders.Index)
	route.Middleware(auth.Via(inventory.User), can(permissions.Receipts, permissions.View)).Get("/receipt-orders/lookup", receiptorders.Lookup)
	route.Middleware(auth.Via(inventory.User), can(permissions.Receipts, permissions.View)).Get("/receipt-orders/{id}", receiptorders.Show)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP), can(permissions.Receipts, permissions.Edit)).Post("/receipt-orders", receiptorders.Store)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP), can(permissions.Receipts, permissions.Edit)).Post("/receipt-orders/{id}/receive", orderreceipts.Store)
	route.Middleware(auth.Via(inventory.User), can(permissions.Members, permissions.View)).Get("/roles", roles.Index)
	route.Middleware(auth.Via(inventory.User), can(permissions.Members, permissions.View)).Get("/members", members.Index)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP), can(permissions.Members, permissions.Edit)).Put("/members/{id}/role", memberroles.Update)
	route.Middleware(auth.Via(inventory.User), web.MiddlewareFunc(writesPerIP), can(permissions.Members, permissions.Edit)).Put("/members/{id}/status", memberstatuses.Update)
}

// WritesPerIPPerMinute 限制每個訪客 IP 的登入後寫入次數。框架對已登入者依 user ID 計數，
// 示範站共用帳號時會變成所有訪客共用額度，因此改以解析後的真實 IP 為 key。
const WritesPerIPPerMinute = 60

func writesPerIP(r *web.Request, next web.Next) *web.Response {
	return middleware.ThrottlePerMinute(WritesPerIPPerMinute).WithBucket("inventory-writes").WithKey("ip:"+r.IP()).Handle(r, next)
}

// can 依資料庫目前的職位檢查權限；寫入動作在交易內還會再確認一次。
func can(feature permissions.Feature, action permissions.Action) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		allowed, err := actions.Allowed(r, models.CurrentUser(r).ID, feature, action)
		if err != nil {
			return web.Fail(err)
		}
		if allowed {
			return next(r)
		}
		if feature == permissions.Receipts && action == permissions.Edit {
			return web.Abortf(403, "receipt_forbidden") // 既有契約的錯誤代碼
		}
		return web.Abortf(403, "permission_denied")
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
