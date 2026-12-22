package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"app/actions"
	"app/bootstrap"
	"app/database/factories"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/laraveltest"
)

func shippingInput(products []int64, quantity int64) actions.ShippingInput {
	input := actions.ShippingInput{}
	for _, p := range products {
		input.Lines = append(input.Lines, actions.ShippingInputLine{ProductID: p, Quantity: quantity})
	}
	return input
}

func stockTotal(t *testing.T, ctx context.Context) string {
	t.Helper()
	row, err := db.SelectOne[struct{ Total string }](ctx, "select sum(stock)::text as total from products")
	if err != nil {
		t.Fatal(err)
	}
	return row.Total
}

func TestShippingCreatePickCompletePrintWithoutStockChange(t *testing.T) {
	ctx, actor, supplier, products, location := orderFixture(t)
	// 第一個品項先點收入庫取得儲位；第二、三個沒有儲位資料。
	receipt, err := actions.CreateReceiptOrder(ctx, actor, "ship-receipt-001", expectedInput(supplier, products[:1]))
	if err != nil {
		t.Fatal(err)
	}
	quantity := int64(5)
	if _, err := actions.ReceiveReceiptOrder(ctx, actor, receipt.ID, actions.ReceiveInput{Lines: []actions.ReceivedLine{{LineID: receipt.Lines[0].ID, ReceivedQuantity: &quantity, LocationID: location, Condition: "good"}}}); err != nil {
		t.Fatal(err)
	}
	before := stockTotal(t, ctx)

	input := shippingInput([]int64{products[2], products[0]}, 2)
	first, err := actions.CreateShippingOrder(ctx, actor, "ship-order-001", input)
	if err != nil {
		t.Fatal(err)
	}
	if first.Status != "pending" || !strings.HasPrefix(first.Number, "SO-") || first.LineCount != 2 || first.Quantity != 4 || first.Lines[0].LocationCode == nil || *first.Lines[0].LocationCode != "A-01" || first.Lines[1].LocationCode != nil {
		t.Fatalf("出貨單內容錯誤：%+v", first)
	}
	replay, err := actions.CreateShippingOrder(ctx, actor, "ship-order-001", input)
	if err != nil || replay.ID != first.ID {
		t.Fatalf("重送應回原單：%v", err)
	}
	if _, err := actions.CreateShippingOrder(ctx, actor, "ship-order-001", shippingInput(products[:1], 1)); !errors.Is(err, actions.ErrReceiptConflict) {
		t.Fatal(err)
	}
	second, err := actions.CreateShippingOrder(ctx, actor, "ship-order-002", shippingInput(products[1:2], 3))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []actions.ShippingInput{{}, shippingInput([]int64{products[0], products[0]}, 1), shippingInput(products[:1], 0), shippingInput(products[:1], 1000001)} {
		if _, err := actions.CreateShippingOrder(ctx, actor, "ship-order-bad", bad); !errors.Is(err, actions.ErrShippingInput) {
			t.Fatalf("應拒絕：%+v %v", bad, err)
		}
	}
	if _, err := actions.CreateShippingOrder(ctx, actor, "short", input); !errors.Is(err, actions.ErrReceiptKey) {
		t.Fatal(err)
	}
	if _, err := actions.CreateShippingOrder(ctx, actor, "ship-order-404", shippingInput([]int64{999999}, 1)); !errors.Is(err, actions.ErrShippingNotFound) {
		t.Fatal(err)
	}

	// 揀貨前可先列印，狀態不變。
	printed, err := actions.PrintShippingOrders(ctx, actor, actions.ShippingBatch{OrderIDs: []int64{second.ID}})
	if err != nil || printed[0].Status != "pending" || printed[0].PrintedAt == nil {
		t.Fatalf("先列印結果錯誤：%+v %v", printed, err)
	}
	batch := actions.ShippingBatch{OrderIDs: []int64{second.ID, first.ID}}
	list, err := actions.CreatePickList(ctx, actor, "pick-list-001", batch)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(list.Number, "PK-") || list.OrderCount != 2 || list.LineCount != 3 || list.Quantity != 7 || list.Lines[0].LocationCode == nil || list.Lines[2].LocationCode != nil || list.CreatedByName == "" {
		t.Fatalf("揀貨單內容錯誤：%+v", list)
	}
	again, err := actions.CreatePickList(ctx, actor, "pick-list-001", batch)
	if err != nil || again.ID != list.ID {
		t.Fatalf("重送應回原揀貨單：%v", err)
	}
	if _, err := actions.CreatePickList(ctx, actor, "pick-list-001", actions.ShippingBatch{OrderIDs: []int64{first.ID}}); !errors.Is(err, actions.ErrReceiptConflict) {
		t.Fatal(err)
	}
	if _, err := actions.CreatePickList(ctx, actor, "pick-list-002", actions.ShippingBatch{OrderIDs: []int64{first.ID}}); !errors.Is(err, actions.ErrShippingState) {
		t.Fatal(err)
	}
	for _, ids := range [][]int64{nil, {0}, {first.ID, first.ID}, make([]int64, 51)} {
		if _, err := actions.CreatePickList(ctx, actor, "pick-list-bad", actions.ShippingBatch{OrderIDs: ids}); !errors.Is(err, actions.ErrShippingInput) {
			t.Fatalf("應拒絕 %v：%v", ids, err)
		}
	}

	completed, err := actions.CompletePickList(ctx, actor, list.ID)
	if err != nil || completed.Status != "completed" || completed.CompletedAt == nil || completed.CompletedByName == nil {
		t.Fatalf("揀貨完成錯誤：%+v %v", completed, err)
	}
	repeated, err := actions.CompletePickList(ctx, actor, list.ID)
	if err != nil || !repeated.CompletedAt.Equal(*completed.CompletedAt) {
		t.Fatalf("重送完成不一致：%v", err)
	}
	if _, err := actions.CompletePickList(ctx, actor, 999999); !errors.Is(err, actions.ErrShippingNotFound) {
		t.Fatal(err)
	}
	for id, status := range map[int64]string{first.ID: "picked", second.ID: "packing"} {
		o, err := actions.FindShippingOrder(ctx, id)
		if err != nil || o.Status != status {
			t.Fatalf("狀態應為 %s：%+v %v", status, o, err)
		}
	}
	once, err := actions.PrintShippingOrders(ctx, actor, batch)
	if err != nil || once[0].Status != "packing" || once[1].Status != "packing" {
		t.Fatalf("列印後應待包裝：%+v %v", once, err)
	}
	twice, err := actions.PrintShippingOrders(ctx, actor, batch)
	if err != nil || !twice[0].PrintedAt.Equal(*once[0].PrintedAt) || !twice[1].PrintedAt.Equal(*printed[0].PrintedAt) {
		t.Fatalf("重印應保留第一次列印時間：%v", err)
	}
	if after := stockTotal(t, ctx); after != before {
		t.Fatalf("不應變更庫存：%s -> %s", before, after)
	}
}

func TestShippingBatchRejectedAsAWhole(t *testing.T) {
	ctx, actor, _, products, _ := orderFixture(t)
	order, err := actions.CreateShippingOrder(ctx, actor, "ship-atomic-001", shippingInput(products[:1], 1))
	if err != nil {
		t.Fatal(err)
	}
	batch := actions.ShippingBatch{OrderIDs: []int64{order.ID, 999999}}
	if _, err := actions.CreatePickList(ctx, actor, "pick-atomic-001", batch); !errors.Is(err, actions.ErrShippingNotFound) {
		t.Fatal(err)
	}
	if _, err := actions.PrintShippingOrders(ctx, actor, batch); !errors.Is(err, actions.ErrShippingNotFound) {
		t.Fatal(err)
	}
	after, err := actions.FindShippingOrder(ctx, order.ID)
	if err != nil || after.Status != "pending" || after.PrintedAt != nil {
		t.Fatalf("不應部分寫入：%+v %v", after, err)
	}
}

func TestShippingHTTPAuthorizationAndErrors(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	writes := []string{"/api/shipping-orders", "/api/shipping-orders/print", "/api/pick-lists", "/api/pick-lists/1/complete"}
	reads := []string{"/api/shipping-orders", "/api/shipping-orders/1", "/api/pick-lists/1"}
	for _, path := range reads {
		client.GetJSON(path).AssertStatus(401)
	}
	for _, path := range writes {
		client.PostJSON(path, map[string]any{}).AssertStatus(401)
	}
	viewer := client.Create(factories.User)
	browser := client.ActingAs(&viewer).WithHeader("Idempotency-Key", "viewer-key-001")
	body := map[string]any{"order_ids": []int64{1}, "lines": []any{}}
	for _, path := range writes {
		browser.PostJSON(path, body).AssertStatus(403)
	}
	browser.GetJSON("/api/shipping-orders").AssertOK().AssertJSONPath("counts.all", 0).AssertJSONCount("data", 0)
	browser.GetJSON("/api/shipping-orders/1").AssertStatus(404)
	browser.GetJSON("/api/pick-lists/1").AssertStatus(404)
	for _, query := range []string{"status=shipped", "limit=0", "limit=101", "page=0", "page=abc"} {
		browser.GetJSON("/api/shipping-orders?" + query).AssertStatus(422)
	}

	operator := client.Create(factories.User)
	if _, err := db.Exec(ctx, "update users set inventory_role='operator' where id=?", operator.ID); err != nil {
		t.Fatal(err)
	}
	product, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values ('SHIP-HTTP','出貨合成商品',3) returning id")
	if err != nil {
		t.Fatal(err)
	}
	writer := client.ActingAs(&operator).WithHeader("Idempotency-Key", "http-ship-key-001")
	order := writer.PostJSON("/api/shipping-orders", shippingInput([]int64{product.ID}, 2)).AssertOK().AssertJSONPath("data.status", "pending").AssertJSONPath("data.quantity", "2").JSON[struct {
		Data actions.ShippingOrder `json:"data"`
	}]()
	writer.PostJSON("/api/shipping-orders", shippingInput([]int64{product.ID}, 1)).AssertStatus(409)
	writer.PostJSON("/api/shipping-orders", shippingInput(nil, 1)).AssertStatus(422)
	batch := actions.ShippingBatch{OrderIDs: []int64{order.Data.ID}}
	list := writer.PostJSON("/api/pick-lists", batch).AssertOK().AssertJSONPath("data.status", "open").JSON[struct {
		Data actions.PickList `json:"data"`
	}]()
	writer.WithHeader("Idempotency-Key", "http-ship-key-002").PostJSON("/api/pick-lists", batch).AssertStatus(409)
	writer.PostJSON(fmt.Sprintf("/api/pick-lists/%d/complete", list.Data.ID), map[string]any{}).AssertOK().AssertJSONPath("data.status", "completed")
	writer.PostJSON("/api/shipping-orders/print", batch).AssertOK().AssertJSONPath("data.0.status", "packing")
	browser.GetJSON(fmt.Sprintf("/api/shipping-orders/%d", order.Data.ID)).AssertOK().AssertJSONPath("data.status", "packing")
	browser.GetJSON(fmt.Sprintf("/api/pick-lists/%d", list.Data.ID)).AssertOK().AssertJSONCount("data.lines", 1)
	browser.GetJSON("/api/shipping-orders?status=packing&limit=1").AssertOK().AssertJSONPath("counts.packing", 1).AssertJSONPath("pagination.total", 1).AssertJSONPath("data.0.lines.0.sku", "SHIP-HTTP")
}

func TestShippingConcurrentConnections(t *testing.T) {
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
	// 寫入動作需要應用程式時鐘，因此以未包交易的應用程式 context 掛上獨立連線池。
	application := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"SESSION_DRIVER": "memory", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync",
		"BROADCAST_CONNECTION": "discard", "WORKFLOW_STORE": "memory", "OTEL_SDK_DISABLED": "true",
	}))
	ctx, cancel := context.WithTimeout(pool.Context(application.Context()), 20*time.Second)
	defer cancel()
	stamp := time.Now().UnixNano()
	actor, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into users(name,email,password,inventory_role) values ('併發出貨',?,'fixture-only','operator') returning id", fmt.Sprintf("shipping-%d@example.invalid", stamp))
	if err != nil {
		t.Fatal(err)
	}
	product, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values (?,'併發出貨商品',10) returning id", fmt.Sprintf("shipping-%d", stamp))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		db.Exec(ctx, "delete from shipping_order_lines where product_id=?", product.ID)
		db.Exec(ctx, "delete from shipping_orders where user_id=?", actor.ID)
		db.Exec(ctx, "delete from pick_lists where user_id=?", actor.ID)
		db.Exec(ctx, "delete from products where id=?", product.ID)
		db.Exec(ctx, "delete from users where id=?", actor.ID)
	}()
	// run 讓四個請求同時起跑，回傳各自的錯誤。
	run := func(work func(i int) error) []error {
		start := make(chan struct{})
		errs := make([]error, 4)
		var group sync.WaitGroup
		for i := range errs {
			group.Add(1)
			go func() {
				defer group.Done()
				<-start
				errs[i] = work(i)
			}()
		}
		close(start)
		group.Wait()
		return errs
	}
	count := func(query string) int64 {
		t.Helper()
		row, err := db.SelectOne[struct{ Count int64 }](ctx, query, actor.ID)
		if err != nil {
			t.Fatal(err)
		}
		return row.Count
	}
	requireAllOK := func(errs []error) {
		t.Helper()
		if err := errors.Join(errs...); err != nil {
			t.Fatal(err)
		}
	}
	requireAllOK(run(func(int) error {
		_, err := actions.CreateShippingOrder(ctx, actor.ID, "same-order-key", shippingInput([]int64{product.ID}, 2))
		return err
	}))
	if n := count("select count(*) as count from shipping_orders where user_id=?"); n != 1 {
		t.Fatalf("相同鍵只應建立一張：%d", n)
	}
	row, err := db.SelectOne[struct{ ID int64 }](ctx, "select id from shipping_orders where user_id=?", actor.ID)
	if err != nil {
		t.Fatal(err)
	}
	batch := actions.ShippingBatch{OrderIDs: []int64{row.ID}}
	var listID int64
	var mu sync.Mutex
	won := 0
	for _, err := range run(func(i int) error {
		list, err := actions.CreatePickList(ctx, actor.ID, fmt.Sprintf("race-pick-key-%d", i), batch)
		if err == nil {
			mu.Lock()
			listID = list.ID
			mu.Unlock()
		}
		return err
	}) {
		if err == nil {
			won++
		} else if !errors.Is(err, actions.ErrShippingState) {
			t.Fatal(err)
		}
	}
	if won != 1 || count("select count(*) as count from pick_lists where user_id=?") != 1 {
		t.Fatalf("同一出貨單只能排入一張揀貨單：%d", won)
	}
	requireAllOK(run(func(i int) error {
		if i%2 == 0 {
			_, err := actions.CompletePickList(ctx, actor.ID, listID)
			return err
		}
		_, err := actions.PrintShippingOrders(ctx, actor.ID, batch)
		return err
	}))
	final, err := actions.FindShippingOrder(ctx, row.ID)
	stock, stockErr := db.SelectOne[struct{ Stock int64 }](ctx, "select stock from products where id=?", product.ID)
	if err != nil || stockErr != nil || final.Status != "packing" || stock.Stock != 10 {
		t.Fatalf("並行完成與列印後應待包裝且庫存不變：%+v %+v %v %v", final, stock, err, stockErr)
	}
}
