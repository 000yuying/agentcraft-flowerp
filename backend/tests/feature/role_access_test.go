package feature_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"app/actions"
	"app/database/migrations"
	"app/models"
	"app/support/permissions"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

// roleAccess 逐條寫死每個職位能不能用，不從權限定義推導；權限表或路由宣告改錯都會失敗。
// 主＝倉管主任、採＝採購、收＝收貨員、揀＝揀貨員、出＝出貨員、會＝會計、管＝系統管理員、入＝入庫員、檢＝檢視者。
var roleAccess = map[string]string{
	"GET /api/inventory-overview":               "主採收揀會入檢",
	"GET /api/products":                         "主採收揀會入檢",
	"GET /api/storage-locations":                "主採收揀會入檢",
	"POST /api/stock-checks":                    "主採收揀會入檢",
	"GET /api/dashboard":                        "主會入檢",
	"POST /api/receipts":                        "主收入",
	"GET /api/receipt-orders":                   "主採收會入檢",
	"GET /api/receipt-orders/lookup":            "主採收會入檢",
	"GET /api/receipt-orders/{id}":              "主採收會入檢",
	"POST /api/receipt-orders":                  "主收入",
	"POST /api/receipt-orders/{id}/receive":     "主收入",
	"GET /api/receipt-orders/{id}/batches":      "主採收會入檢",
	"POST /api/receipt-orders/{id}/batches":     "主收入",
	"GET /api/suppliers":                        "主採收會入檢",
	"GET /api/suppliers/similar":                "主採收會入檢",
	"GET /api/suppliers/{id}":                   "主採收會入檢",
	"POST /api/suppliers":                       "主採入",
	"PUT /api/suppliers/{id}":                   "主採入",
	"GET /api/purchase-orders":                  "主採收會入檢",
	"GET /api/purchase-orders/{id}":             "主採收會入檢",
	"POST /api/purchase-orders":                 "主採入",
	"PUT /api/purchase-orders/{id}":             "主採入",
	"POST /api/purchase-orders/{id}/submission": "主採入",
	"POST /api/purchase-orders/{id}/approval":   "主",
	"POST /api/purchase-orders/{id}/rejection":  "主",
	"GET /api/return-orders":                    "主採收出會入檢",
	"GET /api/return-orders/{id}":               "主採收出會入檢",
	"POST /api/return-orders":                   "主採收入",
	"GET /api/scraps":                           "主採收揀出會入檢",
	"GET /api/scraps/{id}":                      "主採收揀出會入檢",
	"POST /api/scraps":                          "主收揀出入",
	"GET /api/stocktakes":                       "主入檢",
	"GET /api/stocktakes/{id}":                  "主入檢",
	"POST /api/stocktakes":                      "主入",
	"PUT /api/stocktakes/{id}/lines/{line}":     "主入",
	"POST /api/stocktakes/{id}/submission":      "主入",
	"POST /api/stocktakes/{id}/approval":        "主",
	"POST /api/stocktakes/{id}/rejection":       "主",
	"GET /api/roles":                            "主管",
	"GET /api/members":                          "主管",
	"PUT /api/members/{id}/role":                "主管",
	"PUT /api/members/{id}/status":              "主管",
}

var roleMarks = map[string]string{"manager": "主", "purchaser": "採", "receiver": "收", "picker": "揀", "shipper": "出", "accountant": "會", "admin": "管", "operator": "入", "viewer": "檢"}

func TestRoleAccessTable(t *testing.T) {
	client := tests.New(t)
	var routes []contractRoute
	if err := json.Unmarshal([]byte(client.Command("route:list --json").AssertSuccessful().Stdout), &routes); err != nil {
		t.Fatal(err)
	}
	registered := registeredJSONOperations(routes)
	for operation := range registered {
		if permissionExempt[operation] == "" && roleAccess[operation] == "" {
			t.Errorf("%s 沒有列入職位對照表", operation)
		}
	}
	parameter := regexp.MustCompile(`\{[^}]+\}`)
	for _, role := range permissions.Roles {
		user := roleUser(t, client, role.Key)
		browser := client.WithToken(loginToken(t, client, user.ID)).WithIP(fmt.Sprintf("192.0.2.%d", user.ID%250+1))
		for operation, allowed := range roleAccess {
			if _, ok := registered[operation]; !ok {
				t.Errorf("%s 已不存在，請更新對照表", operation)
			}
			method, path, _ := strings.Cut(operation, " ")
			status := sendJSON(t, browser, method, parameter.ReplaceAllString(path, "999999"))
			want := strings.Contains(allowed, roleMarks[role.Key])
			if want == (status == 403) || status == 401 || status == 429 || status >= 500 {
				t.Errorf("%s 以%s呼叫得到 %d，應允許＝%v", operation, role.Name, status, want)
			}
		}
	}
}

// 直接呼叫寫入動作、跳過路由檢查：交易內必須用同一份權限再擋一次，停用的帳號也一樣。
func TestWritesRecheckPermissionInTransaction(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	const missing, key = int64(999999), "recheck-key-001"
	review := actions.ReviewInput{}
	writes := map[string]struct {
		allowed string
		denied  error
		run     func(context.Context, int64) error
	}{
		"建立採購單": {"主採入", actions.ErrPurchaseForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.CreatePurchaseOrder(ctx, actor, key, actions.PurchaseOrderInput{})
			return err
		}},
		"修改採購單": {"主採入", actions.ErrPurchaseForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.UpdatePurchaseOrder(ctx, actor, missing, actions.PurchaseOrderUpdate{})
			return err
		}},
		"送審採購單": {"主採入", actions.ErrPurchaseForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.SubmitPurchaseOrder(ctx, actor, missing, 1)
			return err
		}},
		"核准採購單": {"主", actions.ErrApprovalForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.ApprovePurchaseOrder(ctx, actor, missing, 1)
			return err
		}},
		"退回採購單": {"主", actions.ErrApprovalForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.RejectPurchaseOrder(ctx, actor, missing, actions.PurchaseDecision{Revision: 1, Reason: "other"})
			return err
		}},
		"建立供應商": {"主採入", actions.ErrSupplierForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.CreateSupplier(ctx, actor, key, actions.SupplierInput{Name: "合成供應商", TaxID: "12345678", Phone: "02-0000-0000", PaymentTerms: "cod", Products: []actions.SupplierProductInput{{ProductID: missing, UnitPrice: 1}}})
			return err
		}},
		"修改供應商": {"主採入", actions.ErrSupplierForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.UpdateSupplier(ctx, actor, missing, actions.SupplierUpdate{SupplierInput: actions.SupplierInput{Name: "合成供應商", TaxID: "12345678", Phone: "02-0000-0000", PaymentTerms: "cod", Status: "active"}, Revision: 1})
			return err
		}},
		"登記退貨": {"主採收入", actions.ErrReceiptForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.CreateReturnOrder(ctx, actor, key, actions.ReturnInput{})
			return err
		}},
		"登記報廢": {"主收揀出入", actions.ErrScrapForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.RegisterScrap(ctx, actor, key, actions.ScrapInput{ProductID: missing, Quantity: 1, Reason: "dropped"})
			return err
		}},
		"分批收貨": {"主收入", actions.ErrReceiptForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.ReceiveBatch(ctx, actor, missing, key, actions.ReceiveInput{})
			return err
		}},
		"建立盤點": {"主入", actions.ErrStocktakeForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.CreateStocktake(ctx, actor, key, actions.StocktakeInput{})
			return err
		}},
		"填寫盤點": {"主入", actions.ErrStocktakeForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.RecordCount(ctx, actor, missing, 1, actions.CountInput{Missing: true})
			return err
		}},
		"送出盤點": {"主入", actions.ErrStocktakeForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.SubmitStocktake(ctx, actor, missing)
			return err
		}},
		"覆核盤點": {"主", actions.ErrStocktakeForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.ApproveStocktake(ctx, actor, missing, review)
			return err
		}},
		"退回盤點": {"主", actions.ErrStocktakeForbidden, func(ctx context.Context, actor int64) error {
			_, err := actions.RejectStocktake(ctx, actor, missing, review)
			return err
		}},
	}
	for _, role := range permissions.Roles {
		user := roleUser(t, client, role.Key)
		for name, write := range writes {
			err := write.run(ctx, user.ID)
			if want := strings.Contains(write.allowed, roleMarks[role.Key]); err == nil || want == errors.Is(err, write.denied) {
				t.Errorf("%s 由%s執行得到 %v，應允許＝%v", name, role.Name, err, want)
			}
		}
	}
	disabled := roleUser(t, client, "manager")
	if _, err := db.Exec(ctx, "update users set disabled_at=current_timestamp where id=?", disabled.ID); err != nil {
		t.Fatal(err)
	}
	for name, write := range writes {
		if err := write.run(ctx, disabled.ID); !errors.Is(err, write.denied) {
			t.Errorf("%s 應拒絕已停用的倉管主任：%v", name, err)
		}
	}
}

// 倉管主任同時能建立與核准，仍不能處理自己的單；由另一位倉管主任處理則可以。
func TestManagerCannotDecideOwnDocuments(t *testing.T) {
	e := stocktakeFixture(t)
	first := roleUser(t, e.client, "manager")
	own, other := e.client.ActingAs(&first), e.client.ActingAs(&e.reviewer)

	supplier, err := db.SelectOne[struct{ ID int64 }](e.ctx, "insert into suppliers(code,name) values ('OWN-SUP','合成供應商') returning id")
	if err != nil {
		t.Fatal(err)
	}
	price := int64(100)
	order := own.WithHeader("Idempotency-Key", "own-order-001").PostJSON("/api/purchase-orders", actions.PurchaseOrderInput{SupplierID: supplier.ID, Lines: []actions.PurchaseLineInput{{ProductID: e.products[0], Quantity: 1, UnitPrice: &price}}}).AssertOK().JSON[purchaseResponse]().Data
	order = own.PostJSON(purchasePath(order, "submission"), actions.PurchaseDecision{Revision: order.Revision}).AssertOK().JSON[purchaseResponse]().Data
	decision := actions.PurchaseDecision{Revision: order.Revision, Reason: "other"}
	for _, action := range []string{"approval", "rejection"} {
		own.PostJSON(purchasePath(order, action), decision).AssertStatus(403).AssertJSONPath("message", "self_approval")
	}
	other.PostJSON(purchasePath(order, "approval"), decision).AssertOK()

	e.counter = first
	stocktake := e.countAll(t, e.create(t, "own-count-001"), []*int64{quantity(9), quantity(20), quantity(30)})
	path := fmt.Sprintf("/api/stocktakes/%d", stocktake.ID)
	own.PostJSON(path+"/submission", map[string]any{}).AssertOK()
	for _, action := range []string{"/approval", "/rejection"} {
		own.PostJSON(path+action, map[string]any{}).AssertStatus(403).AssertJSONPath("message", "stocktake_self_review")
	}
	other.PostJSON(path+"/approval", map[string]any{}).AssertOK()
}

// 模擬已合併 #30 的資料庫：升級後入庫員與檢視者能做的事照舊，逐一帳號設定的核准資格失效而不是換成職位。
func TestUpgradeFromPersonalApproversKeepsExistingAccess(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	operator, viewer := roleUser(t, client, "operator"), roleUser(t, client, "viewer")
	for _, statement := range []string{
		"alter table users add column purchase_approval_limit bigint check(purchase_approval_limit >= 0)",
		fmt.Sprintf("update users set purchase_approval_limit=100000 where id in (%d,%d)", operator.ID, viewer.ID),
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	tokens := map[string]string{"入": loginToken(t, client, operator.ID), "檢": loginToken(t, client, viewer.ID)}
	ran := false
	for _, migration := range migrations.All {
		if migration.Name == "2026_12_23_000044_drop_personal_approvers" {
			if err := migration.Run(ctx); err != nil {
				t.Fatal(err)
			}
			ran = true
		}
	}
	if !ran {
		t.Fatal("找不到 migration")
	}
	client.AssertDatabaseHas("users", db.Values{"id": operator.ID, "inventory_role": "operator"})
	client.AssertDatabaseHas("users", db.Values{"id": viewer.ID, "inventory_role": "viewer"})
	parameter := regexp.MustCompile(`\{[^}]+\}`)
	for mark, token := range tokens {
		browser := client.WithToken(token)
		for operation, allowed := range roleAccess {
			method, path, _ := strings.Cut(operation, " ")
			status := sendJSON(t, browser, method, parameter.ReplaceAllString(path, "999999"))
			if want := strings.Contains(allowed, mark); want == (status == 403) || status == 401 || status == 429 || status >= 500 {
				t.Errorf("升級後 %s 以「%s」呼叫得到 %d，應允許＝%v", operation, mark, status, want)
			}
		}
	}
}

// 示範站：用重置建立的共用帳號走完採購核准與盤點覆核；再重置後單據清空、帳號與職位復原。
func TestDemoAccountsCompleteApprovalFlows(t *testing.T) {
	password := rand.Text()
	t.Setenv("FLOWERP_DEMO_PASSWORD", password)
	client := tests.New(t, laraveltest.Env(map[string]string{"DATABASE_URL": demoDatabaseURL(t), "FLOWERP_DEMO_MODE": "true"}))
	for round := range 2 {
		client.Command("inventory:demo-reset").AssertSuccessful()
		for _, table := range []string{"purchase_orders", "stocktakes", "member_changes"} {
			client.AssertDatabaseCount(table, 0)
		}
		login := func(role string) *laraveltest.Client {
			t.Helper()
			var token string
			visitor := client.WithIP(fmt.Sprintf("198.51.100.%d", round+1))
			visitor.PostJSON("/api/session", map[string]any{"email": role + "@test.com", "password": password}).AssertOK().AssertJSONPathWhere("token", func(value string) bool { token = value; return true })
			return visitor.WithToken(token).WithHeader("Idempotency-Key", "demo-flow-key-001")
		}
		purchaser, manager, operator := login("purchaser"), login("manager"), login("operator")
		data, err := db.SelectOne[struct{ Product, Supplier, Location int64 }](client.Context(), "select (select min(id) from products) as product,(select min(id) from suppliers) as supplier,(select min(id) from storage_locations) as location")
		if err != nil {
			t.Fatal(err)
		}
		price := int64(100)
		order := purchaser.PostJSON("/api/purchase-orders", actions.PurchaseOrderInput{SupplierID: data.Supplier, Lines: []actions.PurchaseLineInput{{ProductID: data.Product, Quantity: 1, UnitPrice: &price}}}).AssertOK().JSON[purchaseResponse]().Data
		order = purchaser.PostJSON(purchasePath(order, "submission"), actions.PurchaseDecision{Revision: order.Revision}).AssertOK().JSON[purchaseResponse]().Data
		decision := actions.PurchaseDecision{Revision: order.Revision}
		purchaser.PostJSON(purchasePath(order, "approval"), decision).AssertStatus(403).AssertJSONPath("message", "approval_forbidden")
		manager.PostJSON(purchasePath(order, "approval"), decision).AssertOK()

		stocktake := operator.PostJSON("/api/stocktakes", actions.StocktakeInput{LocationID: data.Location, ProductIDs: []int64{data.Product}}).AssertOK().JSON[struct {
			Data actions.Stocktake `json:"data"`
		}]().Data
		path := fmt.Sprintf("/api/stocktakes/%d", stocktake.ID)
		operator.PutJSON(fmt.Sprintf("%s/lines/%d", path, stocktake.Lines[0].ID), map[string]any{"counted_quantity": 7}).AssertOK()
		operator.PostJSON(path+"/submission", map[string]any{}).AssertOK()
		operator.PostJSON(path+"/approval", map[string]any{}).AssertStatus(403).AssertJSONPath("message", "stocktake_forbidden")
		manager.PostJSON(path+"/approval", map[string]any{}).AssertOK()
		client.AssertDatabaseHas("products", db.Values{"id": data.Product, "stock": 7})

		// 共用帳號不能被訪客改掉，否則其他人在下次重置前都走不完流程。
		shared, err := db.SelectOne[models.User](client.Context(), "select * from users where email='purchaser@test.com'")
		if err != nil {
			t.Fatal(err)
		}
		manager.PutJSON(memberPath(shared.ID, "role"), map[string]any{"role": "viewer"}).AssertStatus(403).AssertJSONPath("message", "demo_account_protected")
		manager.PutJSON(memberPath(shared.ID, "status"), map[string]any{"status": "disabled"}).AssertStatus(403).AssertJSONPath("message", "demo_account_protected")
	}
}
