package feature_test

import (
	"app/database/factories"
	"app/handlers/inventory"
	"app/tests"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go.laravel.com/date"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
)

func TestInventoryOverviewAuthenticationValidationAndEmpty(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/inventory-overview").AssertStatus(401)
	client.WithToken("invalid-token").GetJSON("/api/inventory-overview").AssertStatus(401)
	viewer := client.Create(factories.User)
	browser := client.ActingAs(&viewer)
	browser.GetJSON("/api/inventory-overview").AssertOK().AssertJSONCount("data", 0).AssertJSONPath("pagination.total", 0)
	for _, query := range []string{"low_stock=1", "low_stock=TRUE", "low_stock=x%27", "page=0", "page=-1", "page=1.5", "page=1000001", "page=999999999999999999999", "limit=0", "limit=101", "limit=abc"} {
		browser.GetJSON("/api/inventory-overview?" + query).AssertStatus(422)
	}
	operator := client.Create(factories.User)
	operator.InventoryRole = "operator"
	if _, err := db.Exec(client.Context(), "update users set inventory_role='operator' where id=?", operator.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&operator).GetJSON("/api/inventory-overview").AssertOK()
}

func TestInventoryOverviewCalculationFiltersPaginationAndReplay(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	supplier, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into suppliers(code,name) values ('overview','總覽供應商') returning id")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		stock, reorder     int64
		transit, suggested string
		low                bool
	}{
		{0, 0, "0", "0", true}, {10, 10, "0", "0", true}, {11, 10, "0", "0", false},
		{2, 10, "5", "3", true}, {2, 10, "8", "0", true}, {2, 10, "12", "0", true},
		{0, 9223372036854775807, "0", "9223372036854775807", true},
		{9223372036854775807, 9223372036854775807, "0", "0", true},
	}
	ids := []int64{}
	for i, tc := range cases {
		p, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock,reorder_level,supplier_id) values (?, ?, ?, ?, ?) returning id", fmt.Sprintf("overview-%d", i), "總覽商品", tc.stock, tc.reorder, supplier.ID)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	for i, quantity := range []int64{2, 3, 8, 12, 100} {
		status := "pending"
		product := ids[3]
		if i == 2 {
			product = ids[4]
		}
		if i == 3 {
			product = ids[5]
		}
		if i == 4 {
			status = "received"
		}
		order, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into receipt_orders(number,user_id,supplier_id,idempotency_key,status) values (?,?,?,?,?) returning id", fmt.Sprintf("overview-%d", i), user.ID, supplier.ID, fmt.Sprintf("overview-key-%d", i), status)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, "insert into receipt_order_lines(order_id,product_id,expected_quantity) values (?,?,?)", order.ID, product, quantity); err != nil {
			t.Fatal(err)
		}
	}
	type List struct {
		Data       []inventory.OverviewProduct `json:"data"`
		Pagination struct {
			Total int64 `json:"total"`
		} `json:"pagination"`
	}
	browser := client.ActingAs(&user)
	first := browser.GetJSON("/api/inventory-overview").AssertOK().AssertJSONPath("pagination.total", len(cases)).AssertJSONCount("data", len(cases)).JSON[List]()
	replay := browser.GetJSON("/api/inventory-overview").AssertOK().JSON[List]()
	if !reflect.DeepEqual(first, replay) {
		t.Fatal("重複 GET 應一致")
	}
	for i, row := range first.Data {
		tc := cases[i]
		if row.ID != ids[i] || row.Stock != fmt.Sprint(tc.stock) || row.ReorderLevel != fmt.Sprint(tc.reorder) || row.InTransit != tc.transit || row.SuggestedQuantity != tc.suggested || row.LowStock != tc.low || row.SupplierID == nil || *row.SupplierID != supplier.ID || row.SupplierName == nil || *row.SupplierName != "總覽供應商" {
			t.Fatalf("計算錯誤：%+v", row)
		}
	}
	browser.GetJSON("/api/inventory-overview?low_stock=true").AssertOK().AssertJSONCount("data", 7).AssertJSONPath("pagination.total", 7)
	browser.GetJSON("/api/inventory-overview?low_stock=false").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", ids[2])
	page := browser.GetJSON("/api/inventory-overview?limit=2&page=2").AssertOK().AssertJSONCount("data", 2).JSON[List]()
	if page.Data[0].ID != ids[2] || page.Data[1].ID != ids[3] {
		t.Fatal("分頁排序錯誤")
	}
	browser.GetJSON("/api/inventory-overview?page=1000000&limit=100").AssertOK().AssertJSONCount("data", 0).AssertJSONPath("pagination.total", 8)
	client.AssertDatabaseCount("receipt_orders", 5)
	client.AssertDatabaseCount("receipt_order_lines", 5)
	client.AssertDatabaseCount("stock_receipts", 0)
	client.AssertDatabaseHas("products", db.Values{"id": ids[3], "stock": 2})
	if _, err := db.Exec(ctx, "update receipt_orders set status='received' where number='overview-0'"); err != nil {
		t.Fatal(err)
	}
	browser.GetJSON("/api/inventory-overview").AssertOK().AssertJSONPath("data.3.in_transit", "3").AssertJSONPath("data.3.suggested_quantity", "5")
}

func TestInventoryOverviewNullSupplier(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	if _, err := db.Exec(client.Context(), "insert into products(sku,name,stock,reorder_level) values ('no-supplier','未指定供應商',0,10)"); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).GetJSON("/api/inventory-overview").AssertOK().AssertJSONPath("data.0.supplier_id", nil).AssertJSONPath("data.0.supplier_name", nil).AssertJSONPath("data.0.suggested_quantity", "10")
}

func TestInventoryOverviewBearerTokenExpiryAndQueryFailure(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := strings.Repeat("overview-fixture-only-", 3)
	digest := sha256.Sum256([]byte(token))
	if _, err := db.Exec(client.Context(), "insert into api_tokens(token_hash,expires_at,user_id) values (?,?,?)", hex.EncodeToString(digest[:]), date.Now(client.Context()).Add(time.Hour), user.ID); err != nil {
		t.Fatal(err)
	}
	response := client.WithToken(token).GetJSON("/api/inventory-overview").AssertOK()
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("庫存快照不應快取")
	}
	if _, err := db.Exec(client.Context(), "update api_tokens set expires_at=? where user_id=?", date.Now(client.Context()).Add(-time.Second), user.ID); err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).GetJSON("/api/inventory-overview").AssertStatus(401)
	if _, err := db.Exec(client.Context(), "drop table receipt_order_lines cascade"); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).GetJSON("/api/inventory-overview").AssertStatus(500)
}
