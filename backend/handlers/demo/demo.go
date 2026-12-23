package demo

import (
	"app/services"
	"go.laravel.com/web"
)

// Show 回傳公開示範站資訊；示範模式關閉時一律 404，回應不含任何密碼。
func Show(r *web.Request) *web.Response {
	demo := services.From(r).Demo
	if !demo.Enabled {
		return web.Abort(404)
	}
	type account struct {
		Email string `json:"email"`
		Role  string `json:"role"`
		Label string `json:"label"`
	}
	accounts := make([]account, 0, 2)
	for _, a := range services.DemoAccounts {
		// 現行前端只認得這兩種角色；其他職位等 ERP-S040 前端完成後再列出。
		if a.Role != "operator" && a.Role != "viewer" {
			continue
		}
		accounts = append(accounts, account{a.Email(), a.Role, a.Name})
	}
	var password *string
	if demo.PasswordError() == nil {
		password = &demo.Password
	}
	return web.JSON(map[string]any{"demo": true, "reset_minutes": demo.ResetMinutes, "accounts": accounts, "password": password}).WithHeader("Cache-Control", "no-store")
}
