package feature_test

import (
	"app/actions"
	"app/commands"
	"app/database/factories"
	"app/tests"
	"context"
	"errors"
	"fmt"
	"go.laravel.com/db"
	"reflect"
	"testing"
	"time"
)

func orderFixture(t *testing.T) (context.Context, int64, int64, []int64, int64) {
	t.Helper()
	ctx, actor, first := receiptFixture(t)
	supplier, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into suppliers(code,name) values ('fixture-supplier','合成供應商') returning id")
	if err != nil {
		t.Fatal(err)
	}
	location, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into storage_locations(code,zone) values ('A-01','測試區') returning id")
	if err != nil {
		t.Fatal(err)
	}
	ids := []int64{first}
	for i := 1; i < 3; i++ {
		p, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values (?, ?, 10) returning id", fmt.Sprintf("fixture-%d", i), "合成品項")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	return ctx, actor, supplier.ID, ids, location.ID
}
func expectedInput(supplier int64, products []int64) actions.OrderInput {
	input := actions.OrderInput{SupplierID: supplier, SupplierReference: "SUP-TEST-001", Note: "合成備註"}
	for _, p := range products {
		input.Lines = append(input.Lines, actions.ExpectedLine{ProductID: p, ExpectedQuantity: 5})
	}
	return input
}
func TestOrderCreateReplayConflictDuplicateAndLookup(t *testing.T) {
	ctx, actor, supplier, products, _ := orderFixture(t)
	input := expectedInput(supplier, products)
	first, err := actions.CreateReceiptOrder(ctx, actor, "test-order-001", input)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := actions.CreateReceiptOrder(ctx, actor, "test-order-001", input)
	if err != nil || !reflect.DeepEqual(first, replay) {
		t.Fatalf("重送不一致：%v", err)
	}
	input.Note = "不同內容"
	if _, err := actions.CreateReceiptOrder(ctx, actor, "test-order-001", input); !errors.Is(err, actions.ErrReceiptConflict) {
		t.Fatal(err)
	}
	input.Lines = append(input.Lines, input.Lines[0])
	if _, err := actions.CreateReceiptOrder(ctx, actor, "test-order-002", input); !errors.Is(err, actions.ErrOrderInput) {
		t.Fatal(err)
	}
	for _, code := range []string{first.Number, first.SupplierReference} {
		o, err := actions.LookupOrder(ctx, code)
		if err != nil || o.ID != first.ID {
			t.Fatalf("查詢失敗：%v", err)
		}
	}
	if _, err := actions.LookupOrder(ctx, "不存在的單號"); !errors.Is(err, actions.ErrOrderNotFound) {
		t.Fatal(err)
	}
}
func TestOrderReceivingPersistsLedgerZeroAndDamagedAndReplay(t *testing.T) {
	ctx, actor, supplier, products, location := orderFixture(t)
	order, err := actions.CreateReceiptOrder(ctx, actor, "test-receive-001", expectedInput(supplier, products))
	if err != nil {
		t.Fatal(err)
	}
	quantities := []int64{5, 4, 0}
	conditions := []string{"good", "item_damaged", "box_damaged"}
	input := actions.ReceiveInput{}
	for i, l := range order.Lines {
		input.Lines = append(input.Lines, actions.ReceivedLine{LineID: l.ID, ReceivedQuantity: &quantities[i], LocationID: location, Condition: conditions[i]})
	}
	if _, err := actions.ReceiveReceiptOrder(ctx, actor, order.ID, actions.ReceiveInput{Lines: input.Lines[:2]}); !errors.Is(err, actions.ErrOrderInput) {
		t.Fatal(err)
	}
	received, err := actions.ReceiveReceiptOrder(ctx, actor, order.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	if received.Status != "received" || *received.Lines[0].StockAfter != 15 || *received.Lines[1].StockAfter != 10 || *received.Lines[2].StockAfter != 10 {
		t.Fatalf("點收庫存錯誤：%+v", received)
	}
	replay, err := actions.ReceiveReceiptOrder(ctx, actor, order.ID, input)
	if err != nil || !reflect.DeepEqual(received, replay) {
		t.Fatalf("點收重送不一致：%v", err)
	}
	quantities[0] = 6
	if _, err := actions.ReceiveReceiptOrder(ctx, actor, order.ID, input); !errors.Is(err, actions.ErrReceiptConflict) {
		t.Fatal(err)
	}
	state, err := db.SelectOne[struct {
		Count    int64
		Quantity int64
	}](ctx, "select count(*) as count,coalesce(sum(quantity),0) as quantity from stock_receipts where receipt_order_id=?", order.ID)
	if err != nil || state.Count != 1 || state.Quantity != 5 {
		t.Fatalf("流水錯誤：%+v %v", state, err)
	}
}
func TestOrderReceivingBoxDamagedAddsStockAndFailureRollsBack(t *testing.T) {
	ctx, actor, supplier, products, location := orderFixture(t)
	order, err := actions.CreateReceiptOrder(ctx, actor, "test-rollback-001", expectedInput(supplier, products[:2]))
	if err != nil {
		t.Fatal(err)
	}
	quantity := int64(3)
	input := actions.ReceiveInput{}
	for _, l := range order.Lines {
		input.Lines = append(input.Lines, actions.ReceivedLine{LineID: l.ID, ReceivedQuantity: &quantity, LocationID: location, Condition: "box_damaged"})
	}
	if _, err := db.Exec(ctx, fmt.Sprintf("alter table stock_receipts add constraint injected_order_failure check(product_id<>%d)", products[1])); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ReceiveReceiptOrder(ctx, actor, order.ID, input); err == nil {
		t.Fatal("預期流水寫入失敗")
	}
	state, err := db.SelectOne[struct {
		Stock int64
		Count int64
	}](ctx, "select stock,(select count(*) from stock_receipts) as count from products where id=?", products[0])
	if err != nil || state.Stock != 10 || state.Count != 0 {
		t.Fatalf("未完整回滾：%+v %v", state, err)
	}
	if _, err := db.Exec(ctx, "alter table stock_receipts drop constraint injected_order_failure"); err != nil {
		t.Fatal(err)
	}
	result, err := actions.ReceiveReceiptOrder(ctx, actor, order.ID, input)
	if err != nil || *result.Lines[0].StockAfter != 13 {
		t.Fatalf("外箱破損應加入庫存：%v", err)
	}
}
func TestNewOrderAPIAuthorizationAndDashboard(t *testing.T) {
	client := tests.New(t)
	for _, path := range []string{"/api/dashboard", "/api/suppliers", "/api/storage-locations", "/api/receipt-orders", "/api/receipt-orders/lookup?code=missing", "/api/receipt-orders/1"} {
		client.GetJSON(path).AssertStatus(401)
	}
	client.PostJSON("/api/receipt-orders", map[string]any{}).AssertStatus(401)
	client.PostJSON("/api/receipt-orders/1/receive", map[string]any{}).AssertStatus(401)
	viewer := client.Create(factories.User)
	browser := client.ActingAs(&viewer)
	browser.PostJSON("/api/receipt-orders", map[string]any{}).AssertStatus(403)
	browser.PostJSON("/api/receipt-orders/1/receive", map[string]any{}).AssertStatus(403)
	browser.GetJSON("/api/dashboard").AssertOK().AssertJSONPath("data.summary.product_count", 0)
	result := browser.GetJSON("/api/dashboard").AssertOK().JSON[struct {
		Data struct {
			Daily []struct {
				Date     string `json:"date"`
				Quantity string `json:"quantity"`
			} `json:"daily"`
		} `json:"data"`
	}]()
	if len(result.Data.Daily) != 30 {
		t.Fatalf("需補足 30 天：%d", len(result.Data.Daily))
	}
	browser.GetJSON("/api/receipt-orders/lookup?code=missing").AssertStatus(404)
	browser.GetJSON("/api/receipt-orders?limit=101").AssertStatus(422)
	browser.GetJSON("/api/receipt-orders?status=invalid").AssertStatus(422)
}
func TestSeedDemoIsRepeatableWithoutResettingExistingData(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "insert into products(sku,name,stock) values ('DEMO-ERP-041','保留既有商品',77)"); err != nil {
		t.Fatal(err)
	}
	if err := commands.SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	type State struct {
		Products  int64
		Orders    int64
		Lines     int64
		Receipts  int64
		Stock     string
		Users     int64
		Locations int64
		Suppliers int64
	}
	query := `select (select count(*) from products) as products,(select count(*) from receipt_orders) as orders,(select count(*) from receipt_order_lines) as lines,(select count(*) from stock_receipts) as receipts,(select sum(stock)::text from products) as stock,(select count(*) from users) as users,(select count(*) from storage_locations) as locations,(select count(*) from suppliers) as suppliers`
	first, err := db.SelectOne[State](ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	if err := commands.SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("products", db.Values{"sku": "DEMO-ERP-041", "name": "保留既有商品", "stock": 77})
	second, err := db.SelectOne[State](ctx, query)
	if err != nil || first != second || first.Products != 42 || first.Orders != 120 || first.Locations != 24 || first.Suppliers != 5 {
		t.Fatalf("重跑改變結果：%+v %+v %v", first, second, err)
	}
}

func TestOrderHTTPCreateReceiveLookupAndErrors(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	if _, err := db.Exec(ctx, "update users set inventory_role='operator' where id=?", user.ID); err != nil {
		t.Fatal(err)
	}
	supplier, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into suppliers(code,name) values ('HTTP-SUP','HTTP 合成供應商') returning id")
	if err != nil {
		t.Fatal(err)
	}
	product, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values ('HTTP-PRODUCT','HTTP 合成商品',10) returning id")
	if err != nil {
		t.Fatal(err)
	}
	location, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into storage_locations(code,zone) values ('D-06','測試區') returning id")
	if err != nil {
		t.Fatal(err)
	}
	browser := client.ActingAs(&user).WithHeader("Idempotency-Key", "http-order-key-001")
	input := expectedInput(supplier.ID, []int64{product.ID})
	result := browser.PostJSON("/api/receipt-orders", input).AssertOK().JSON[struct {
		Data actions.Order `json:"data"`
	}]()
	if len(result.Data.Lines) != 1 || result.Data.Status != "pending" {
		t.Fatalf("建立結果錯誤：%+v", result)
	}
	browser.PostJSON("/api/receipt-orders", input).AssertOK().AssertJSONPath("data.id", result.Data.ID)
	input.Note = "不同備註"
	browser.PostJSON("/api/receipt-orders", input).AssertStatus(409)
	input.Lines = append(input.Lines, input.Lines[0])
	browser.PostJSON("/api/receipt-orders", input).AssertStatus(422)
	for _, code := range []string{result.Data.Number, "SUP-TEST-001"} {
		browser.GetJSON("/api/receipt-orders/lookup?code="+code).AssertOK().AssertJSONPath("data.id", result.Data.ID)
	}
	path := fmt.Sprintf("/api/receipt-orders/%d/receive", result.Data.ID)
	browser.PostJSON(path, actions.ReceiveInput{Lines: []actions.ReceivedLine{}}).AssertStatus(422)
	quantity := int64(5)
	received := actions.ReceiveInput{Lines: []actions.ReceivedLine{{LineID: result.Data.Lines[0].ID, ReceivedQuantity: &quantity, LocationID: location.ID, Condition: "good"}}}
	browser.PostJSON(path, received).AssertOK().AssertJSONPath("data.status", "received")
	browser.PostJSON(path, received).AssertOK()
	quantity = 6
	browser.PostJSON(path, received).AssertStatus(409)
	browser.GetJSON("/api/products").AssertOK().AssertJSONPath("data.0.stock", "15")
	browser.GetJSON("/api/suppliers").AssertOK()
	browser.GetJSON("/api/storage-locations").AssertOK()
	browser.GetJSON("/api/receipt-orders?status=received&limit=1").AssertOK().AssertJSONPath("counts.received", 1)
}

func TestOrderListFiltersPaginationAndValidation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	if err := commands.SeedDemo(client.Context()); err != nil {
		t.Fatal(err)
	}
	browser := client.ActingAs(&user)
	for _, query := range []string{"page=0", "page=1000001", "limit=101", "limit=-1", "supplier_id=0", "supplier_id=1%20or%201=1", "sort=created_at%3Bdrop", "sort=random", "date_from=2026-02-30", "date_from=0000-01-01", "date_from=2026-12-12&date_to=2026-01-01", "status=unknown"} {
		browser.GetJSON("/api/receipt-orders?" + query).AssertStatus(422)
	}
	type List struct {
		Data       []actions.Order `json:"data"`
		Pagination struct {
			Total int64 `json:"total"`
		} `json:"pagination"`
	}
	first := browser.GetJSON("/api/receipt-orders?limit=20&sort=oldest").AssertOK().AssertJSONPath("pagination.total", 120).JSON[List]()
	second := browser.GetJSON("/api/receipt-orders?limit=20&page=2&sort=oldest").AssertOK().JSON[List]()
	if len(first.Data) != 20 || len(second.Data) != 20 || first.Data[19].ID == second.Data[0].ID || first.Data[19].CreatedAt.After(second.Data[0].CreatedAt) {
		t.Fatal("分頁或排序不正確")
	}
	supplier := first.Data[0].SupplierID
	filtered := browser.GetJSON(fmt.Sprintf("/api/receipt-orders?limit=100&status=pending&supplier_id=%d", supplier)).AssertOK().JSON[List]()
	if len(filtered.Data) == 0 {
		t.Fatal("應有待確認資料")
	}
	for _, o := range filtered.Data {
		if o.Status != "pending" || o.SupplierID != supplier {
			t.Fatal("篩選不正確")
		}
	}
	browser.GetJSON("/api/receipt-orders?date_from=1900-01-01&date_to=1900-01-01").AssertOK().AssertJSONPath("pagination.total", 0)
	browser.GetJSON("/api/receipt-orders?page=999").AssertOK().AssertJSONCount("data", 0)
	browser.GetJSON("/api/receipt-orders?limit=20&page=6").AssertOK().AssertJSONCount("data", 20)
	browser.GetJSON("/api/receipt-orders?supplier_id=9223372036854775807").AssertOK().AssertJSONPath("pagination.total", 0)
	newest := browser.GetJSON("/api/receipt-orders?limit=1&sort=newest").AssertOK().JSON[List]()
	if !newest.Data[0].CreatedAt.After(first.Data[0].CreatedAt) {
		t.Fatal("新舊排序未生效")
	}
	day, err := db.SelectOne[struct{ Day string }](client.Context(), "select to_char(created_at at time zone 'Asia/Taipei','YYYY-MM-DD') as day from receipt_orders where id=?", first.Data[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	sameDay := browser.GetJSON("/api/receipt-orders?limit=100&date_from=" + day.Day + "&date_to=" + day.Day).AssertOK().JSON[List]()
	if len(sameDay.Data) == 0 {
		t.Fatal("起迄日應包含指定日期")
	}
	taipei := time.FixedZone("Asia/Taipei", 8*60*60)
	for _, o := range sameDay.Data {
		if o.CreatedAt.In(taipei).Format("2006-01-02") != day.Day {
			t.Fatal("日期區間篩選不正確")
		}
	}
}
