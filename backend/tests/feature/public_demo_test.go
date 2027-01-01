package feature_test

import (
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"app/actions"
	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/support/permissions"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
)

// offlineClient 不連資料庫：登入 API 的空白請求在驗證階段即回 422，但節流已先計數。
func offlineClient(t *testing.T, env map[string]string) *laraveltest.Client {
	vars := map[string]string{
		"APP_ENV": "testing", "SESSION_DRIVER": "memory", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync",
		"BROADCAST_CONNECTION": "discard", "WORKFLOW_STORE": "memory", "OTEL_SDK_DISABLED": "true",
		"TRUSTED_PROXIES": "", "FLOWERP_DEMO_MODE": "false",
	}
	for key, value := range env {
		vars[key] = value
	}
	return laraveltest.New(t, bootstrap.Options(), laraveltest.Env(vars))
}

func exhaustLogin(client *laraveltest.Client) {
	for range 5 {
		client.PostJSON("/api/session", map[string]any{}).AssertStatus(422)
	}
	client.PostJSON("/api/session", map[string]any{}).AssertStatus(429)
}

func TestTrustedProxyForwardedForCountsEachVisitor(t *testing.T) {
	client := offlineClient(t, map[string]string{"TRUSTED_PROXIES": "172.16.0.0/12"})
	tunnel := client.WithIP("172.18.0.2")
	exhaustLogin(tunnel.WithHeader("X-Forwarded-For", "203.0.113.10"))
	tunnel.WithHeader("X-Forwarded-For", "203.0.113.20").PostJSON("/api/session", map[string]any{}).AssertStatus(422)
	// 訪客自帶的左側位址不可信；框架取最右側非受信任位址，偽造無法換到新的額度。
	tunnel.WithHeader("X-Forwarded-For", "198.51.100.99, 203.0.113.10").PostJSON("/api/session", map[string]any{}).AssertStatus(429)
}

func TestUntrustedPeerForwardedForIgnored(t *testing.T) {
	for name, proxies := range map[string]string{"未設定": "", "不在受信任網段": "10.0.0.0/8"} {
		t.Run(name, func(t *testing.T) {
			client := offlineClient(t, map[string]string{"TRUSTED_PROXIES": proxies}).WithIP("172.18.0.2")
			for i := range 5 {
				client.WithHeader("X-Forwarded-For", "203.0.113."+string(rune('1'+i))).PostJSON("/api/session", map[string]any{}).AssertStatus(422)
			}
			client.WithHeader("X-Forwarded-For", "203.0.113.200").PostJSON("/api/session", map[string]any{}).AssertStatus(429)
		})
	}
}

func TestDemoEndpointHiddenWhenDisabled(t *testing.T) {
	password := rand.Text()
	client := offlineClient(t, map[string]string{"FLOWERP_DEMO_PASSWORD": password})
	client.GetJSON("/api/demo").AssertStatus(404).AssertDontSee(password)
}

func TestDemoEndpointShowsAccounts(t *testing.T) {
	password := rand.Text()
	client := offlineClient(t, map[string]string{"FLOWERP_DEMO_MODE": "true", "FLOWERP_DEMO_PASSWORD": password, "FLOWERP_DEMO_RESET_MINUTES": "30"})
	client.GetJSON("/api/demo").AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("demo", true).AssertJSONPath("reset_minutes", 30).AssertJSONPath("password", password).
		AssertJSONPath("accounts.0.email", "operator@test.com").AssertJSONPath("accounts.0.role", "operator").
		AssertJSONPath("accounts.1.role", "purchaser").AssertJSONPath("accounts.2.role", "manager").
		AssertJSONPath("accounts.3.email", "viewer@test.com").AssertJSONPath("accounts.3.role", "viewer").
		AssertJSONCount("accounts", 4)
}

func TestDemoEndpointOmitsInvalidPassword(t *testing.T) {
	client := offlineClient(t, map[string]string{"FLOWERP_DEMO_MODE": "true", "FLOWERP_DEMO_PASSWORD": "short"})
	client.GetJSON("/api/demo").AssertOK().AssertJSONPath("password", nil).AssertDontSee("short")
}

func TestWritesThrottledPerVisitorIP(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "172.16.0.0/12"}))
	// 額度每秒回補一次；固定時間，避免機器忙碌時 60 次請求超過一秒而誤判。
	client.Freeze()
	password := rand.Text()
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(u *models.User) { u.Password = hashed; u.InventoryRole = "operator" })
	tunnel := client.WithIP("172.18.0.2")
	var token string
	tunnel.WithHeader("X-Forwarded-For", "203.0.113.1").PostJSON("/api/session", map[string]any{"email": user.Email, "password": password}).AssertOK().AssertJSONPathWhere("token", func(value string) bool { token = value; return true })
	first := tunnel.WithToken(token).WithHeader("X-Forwarded-For", "203.0.113.10")
	for range 60 {
		first.PostJSON("/api/receipt-orders", map[string]any{}).AssertStatus(422)
	}
	first.PostJSON("/api/receipt-orders", map[string]any{}).AssertStatus(429)
	first.PostJSON("/api/receipts", map[string]any{}).AssertStatus(429)
	// 同一共用帳號、不同訪客 IP 仍有自己的額度。
	tunnel.WithToken(token).WithHeader("X-Forwarded-For", "203.0.113.20").PostJSON("/api/receipt-orders", map[string]any{}).AssertStatus(422)
}

// demoDatabaseURL 把測試庫名稱改成含 demo 段落，讓重置指令的安全閘門放行；仍是框架產生的測試副本。
func demoDatabaseURL(t *testing.T) string {
	given := os.Getenv("DATABASE_URL")
	if given == "" {
		t.Fatal("需要 DATABASE_URL 指向可建立測試庫的 PostgreSQL")
	}
	u, err := url.Parse(given)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "_test") + "_demo"
	return u.String()
}

func TestDemoResetRebuildsData(t *testing.T) {
	password := rand.Text()
	t.Setenv("FLOWERP_DEMO_PASSWORD", password)
	client := tests.New(t, laraveltest.Env(map[string]string{"DATABASE_URL": demoDatabaseURL(t), "FLOWERP_DEMO_MODE": "true"}))
	visitor := client.Create(factories.User)
	if _, err := db.Exec(client.Context(), "insert into products(sku,name,stock) values ('VISITOR-1','訪客新增商品',3)"); err != nil {
		t.Fatal(err)
	}
	// 供應品項靠 cascade 清除；訪客建立的供應商參照使用者，需先於使用者刪除。
	// 訪客建立的單據也必須能被重置清掉，否則外鍵會讓整筆重置回滾。
	for _, query := range []string{
		"insert into suppliers(code,name,created_by) select 'VISITOR-SUP','訪客供應商',id from users limit 1",
		"insert into supplier_products(supplier_id,product_id,unit_price,lead_days) select s.id,p.id,1,1 from suppliers s,products p where s.code='VISITOR-SUP' limit 1",
		"insert into purchase_orders(number,supplier_id,created_by,idempotency_key,request_hash) select 'VISITOR-PO',s.id,u.id,'visitor-po-key','x' from suppliers s,users u limit 1",
		"insert into purchase_order_lines(order_id,product_id,quantity) select o.id,p.id,1 from purchase_orders o,products p limit 1",
		"insert into purchase_order_events(order_id,user_id,action,created_at) select id,created_by,'created',current_timestamp from purchase_orders",
	} {
		if _, err := db.Exec(client.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	manager := roleUser(t, client, "manager")
	if _, err := actions.ChangeMemberRole(client.Context(), manager.ID, visitor.ID, "picker", nil); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		client.Command("inventory:demo-reset").AssertSuccessful().AssertOutputContains("示範資料已重置：商品 42 筆、入庫單 120 筆、示範帳號 9 個").AssertOutputMissing(password)
	}
	client.AssertDatabaseMissing("users", db.Values{"email": visitor.Email})
	client.AssertDatabaseMissing("products", db.Values{"sku": "VISITOR-1"})
	client.AssertDatabaseCount("users", 10)
	client.AssertDatabaseCount("api_tokens", 0)
	client.AssertDatabaseCount("purchase_orders", 0)
	client.AssertDatabaseMissing("suppliers", db.Values{"code": "VISITOR-SUP"})
	client.AssertDatabaseCount("supplier_products", 40)
	client.AssertDatabaseCount("member_changes", 0)
	for _, role := range permissions.Keys() {
		rows, err := model.Query[models.User]().WhereEq("email", role+"@test.com").Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || rows[0].InventoryRole != role || !hash.Check(password, rows[0].Password) {
			t.Fatalf("%s 示範帳號未正確建立", role)
		}
	}
	client.PostJSON("/api/session", map[string]any{"email": "operator@test.com", "password": password}).AssertOK()
}

func TestDemoResetRefusesWithoutGate(t *testing.T) {
	password := rand.Text()
	demoURL := "postgres://user@127.0.0.1/flowerp_demo"
	for _, tc := range []struct {
		name, reason string
		env          map[string]string
	}{
		{"未開示範模式", "FLOWERP_DEMO_MODE=true", map[string]string{"FLOWERP_DEMO_MODE": "false", "FLOWERP_DEMO_PASSWORD": password, "DATABASE_URL": demoURL}},
		{"缺密碼", "FLOWERP_DEMO_PASSWORD", map[string]string{"FLOWERP_DEMO_MODE": "true", "FLOWERP_DEMO_PASSWORD": "", "DATABASE_URL": demoURL}},
		{"非示範庫", "demo 段落", map[string]string{"FLOWERP_DEMO_MODE": "true", "FLOWERP_DEMO_PASSWORD": password, "DATABASE_URL": "postgres://user@127.0.0.1/flowerp"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FLOWERP_DEMO_PASSWORD", tc.env["FLOWERP_DEMO_PASSWORD"])
			tc.env["APP_ENV"] = "production"
			client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(tc.env))
			client.Command("inventory:demo-reset").AssertFailed().AssertErrorOutputContains("拒絕重置").AssertErrorOutputContains(tc.reason)
		})
	}
}
