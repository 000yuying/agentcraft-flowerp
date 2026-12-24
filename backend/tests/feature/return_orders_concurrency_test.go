package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"app/actions"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
)

// 未入帳的損壞品不動庫存，並行退回仍須受點收數量限制，同鍵只成立一張。
func TestDamagedReturnConcurrentConnections(t *testing.T) {
	target := os.Getenv("ERP_CONCURRENCY_DATABASE_URL")
	if target == "" {
		t.Skip("需獨立真實 PostgreSQL：ERP_CONCURRENCY_DATABASE_URL")
	}
	address, err := url.Parse(target)
	if err != nil || (address.Hostname() != "127.0.0.1" && address.Hostname() != "localhost") || !strings.HasSuffix(address.Path, "_concurrency") {
		t.Fatal("只允許本機 _concurrency 驗收資料庫")
	}
	pool, err := db.Open(db.Config{URL: target, MaxConnections: 8}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(pool.Context(tests.New(t).Context()), 20*time.Second)
	defer cancel()
	unique := fmt.Sprint(time.Now().UnixNano())
	insert := func(query string, args ...any) int64 {
		t.Helper()
		row, err := db.SelectOne[struct{ ID int64 }](ctx, query+" returning id", args...)
		if err != nil {
			t.Fatal(err)
		}
		return row.ID
	}
	actor := insert("insert into users(name,email,password,inventory_role) values ('併發退貨',?,'fixture-only','operator')", "return-"+unique+"@example.invalid")
	supplier := insert("insert into suppliers(code,name) values (?,'併發退貨供應商')", "RC-"+unique)
	location := insert("insert into storage_locations(code,zone) values (?,'併發退貨')", unique[len(unique)-16:])
	product := insert("insert into products(sku,name,stock) values (?,'併發退貨商品',10)", "RC-"+unique)
	defer func() {
		db.Exec(ctx, "delete from return_order_lines where product_id=?", product)
		db.Exec(ctx, "delete from return_orders where user_id=?", actor)
		db.Exec(ctx, "delete from receipt_order_lines where product_id=?", product)
		db.Exec(ctx, "delete from receipt_orders where user_id=?", actor)
		db.Exec(ctx, "delete from products where id=?", product)
		db.Exec(ctx, "delete from storage_locations where id=?", location)
		db.Exec(ctx, "delete from suppliers where id=?", supplier)
		db.Exec(ctx, "delete from users where id=?", actor)
	}()
	for _, tc := range []struct {
		name    string
		sameKey bool
		success int
		orders  int64
	}{{"相同鍵只成立一張", true, 4, 1}, {"不同鍵不可超過點收數量", false, 2, 2}} {
		t.Run(tc.name, func(t *testing.T) {
			order, err := actions.CreateReceiptOrder(ctx, actor, "receipt-"+tc.name, actions.OrderInput{SupplierID: supplier, Lines: []actions.ExpectedLine{{ProductID: product, ExpectedQuantity: 5}}})
			if err != nil {
				t.Fatal(err)
			}
			quantity := int64(5)
			if _, err = actions.ReceiveReceiptOrder(ctx, actor, order.ID, actions.ReceiveInput{Lines: []actions.ReceivedLine{{LineID: order.Lines[0].ID, ReceivedQuantity: &quantity, LocationID: location, Condition: "item_damaged"}}}); err != nil {
				t.Fatal(err)
			}
			start, errs := make(chan struct{}), make(chan error, 4)
			for i := range 4 {
				key := "return-" + tc.name
				if !tc.sameKey {
					key = fmt.Sprintf("%s-%d", key, i)
				}
				go func() {
					<-start
					_, err := actions.CreateReturnOrder(ctx, actor, key, actions.ReturnInput{Kind: "supplier", SupplierID: supplier, ReceiptOrderID: &order.ID, Lines: []actions.ReturnLineInput{{ProductID: product, Quantity: 2, Reason: "quality_defect"}}})
					errs <- err
				}()
			}
			close(start)
			success := 0
			for range 4 {
				if err := <-errs; err == nil {
					success++
				} else if !errors.Is(err, actions.ErrReturnExceedsOriginal) {
					t.Fatal(err)
				}
			}
			state, err := db.SelectOne[struct{ Stock, Orders int64 }](ctx, "select stock,(select count(*) from return_orders where receipt_order_id=?) as orders from products where id=?", order.ID, product)
			if err != nil || success != tc.success || state.Orders != tc.orders || state.Stock != 10 {
				t.Fatalf("並行結果錯誤：成功 %d、%+v、%v", success, state, err)
			}
		})
	}
}
