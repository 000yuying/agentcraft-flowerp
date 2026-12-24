package demo

import (
	"app/services"
	"go.laravel.com/web"
)

// listed 是登入頁要列出的職位，依此順序；其他職位的主要畫面完成後再加入。
var listed = []string{"operator", "purchaser", "manager", "viewer"}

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
	accounts := make([]account, 0, len(listed))
	for _, role := range listed {
		for _, a := range services.DemoAccounts {
			if a.Role == role {
				accounts = append(accounts, account{a.Email(), a.Role, a.Name})
			}
		}
	}
	var password *string
	if demo.PasswordError() == nil {
		password = &demo.Password
	}
	return web.JSON(map[string]any{"demo": true, "reset_minutes": demo.ResetMinutes, "accounts": accounts, "password": password}).WithHeader("Cache-Control", "no-store")
}
