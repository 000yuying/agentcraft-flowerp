package feature_test

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"app/database/factories"
	"app/models"
	"app/support/permissions"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

// 不需要權限宣告的操作必須逐一列在這裡並說明原因；其餘 API 都要有權限。
var permissionExempt = map[string]string{
	"GET /api/version":        "公開版本資訊",
	"GET /api/demo":           "公開示範站資訊",
	"POST /api/session":       "登入",
	"GET /api/session":        "登入者查詢自己的權限",
	"DELETE /api/session":     "登入者登出自己",
	"POST /broadcasting/auth": "框架頻道驗證，走 Web 工作階段，不使用 Bearer Token",
}

func roleUser(t *testing.T, client *laraveltest.Client, role string) models.User {
	t.Helper()
	return client.Create(factories.User, func(u *models.User) { u.InventoryRole = role })
}

func allowUnknownRole(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if _, err := db.Exec(client.Context(), "alter table users drop constraint users_inventory_role_check"); err != nil {
		t.Fatal(err)
	}
}

func sendJSON(t *testing.T, client *laraveltest.Client, method, url string) int {
	t.Helper()
	body := map[string]any{}
	switch method {
	case "GET":
		return client.GetJSON(url).Status
	case "POST":
		return client.PostJSON(url, body).Status
	case "PUT":
		return client.PutJSON(url, body).Status
	case "PATCH":
		return client.PatchJSON(url, body).Status
	case "DELETE":
		return client.DeleteJSON(url).Status
	}
	t.Fatalf("尚未支援 %s，請補上", method)
	return 0
}

// 以實際路由逐一呼叫：規格沒宣告權限、路由沒檢查權限，或兩邊不一致都會失敗。
func TestEveryAPIEnforcesDeclaredPermission(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Permission string                     `json:"x-required-permission"`
			Responses  map[string]json.RawMessage `json:"responses"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	client := tests.New(t)
	allowUnknownRole(t, client)
	users := map[string]models.User{"unlisted": roleUser(t, client, "unlisted")}
	for _, role := range permissions.Roles {
		users[role.Key] = roleUser(t, client, role.Key)
	}
	var routes []contractRoute
	if err := json.Unmarshal([]byte(client.Command("route:list --json").AssertSuccessful().Stdout), &routes); err != nil {
		t.Fatal(err)
	}
	parameter := regexp.MustCompile(`\{[^}]+\}`)
	checked := 0
	for operation := range registeredJSONOperations(routes) {
		if permissionExempt[operation] != "" {
			continue
		}
		checked++
		method, path, _ := strings.Cut(operation, " ")
		documented := spec.Paths[path][strings.ToLower(method)]
		feature, action, ok := strings.Cut(documented.Permission, ".")
		if !ok || len(permissions.Holders(permissions.Feature(feature), permissions.Action(action))) == 0 {
			t.Errorf("%s 未在 OpenAPI 宣告有效的 x-required-permission：%q", operation, documented.Permission)
			continue
		}
		for _, status := range []string{"401", "403"} {
			if documented.Responses[status] == nil {
				t.Errorf("%s 的 OpenAPI 缺少 %s", operation, status)
			}
		}
		url := parameter.ReplaceAllString(path, "999999")
		if status := sendJSON(t, client, method, url); status != 401 {
			t.Errorf("%s 未登入應為 401，實際 %d", operation, status)
		}
		for role, user := range users {
			status := sendJSON(t, client.ActingAs(&user).WithIP(fmt.Sprintf("192.0.2.%d", user.ID%250+1)), method, url)
			want := permissions.Allows(role, permissions.Feature(feature), permissions.Action(action))
			if want == (status == 403) || status == 401 || status == 429 || status >= 500 {
				t.Errorf("%s 以 %s 呼叫得到 %d；權限 %s 應允許＝%v", operation, role, status, documented.Permission, want)
			}
		}
	}
	if checked == 0 {
		t.Fatal("沒有檢查到任何 API")
	}
}

func TestRoleConstraintMatchesDefinition(t *testing.T) {
	client := tests.New(t)
	for _, role := range permissions.Keys() {
		roleUser(t, client, role)
	}
	if _, err := db.Exec(client.Context(), "insert into users(name,email,password,inventory_role) values ('未知','unknown@example.invalid','fixture-only','unlisted')"); err == nil {
		t.Fatal("資料庫應拒絕未知職位")
	}
}
