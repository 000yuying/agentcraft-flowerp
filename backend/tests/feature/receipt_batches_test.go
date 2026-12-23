package feature_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"app/actions"
	"app/commands"
	"app/database/factories"
	"app/database/migrations"
	"app/tests"
	"go.laravel.com/db"
)

func received(line, quantity, location int64, condition string) actions.ReceivedLine {
	return actions.ReceivedLine{LineID: line, ReceivedQuantity: &quantity, LocationID: location, Condition: condition}
}
func batchInput(lines ...actions.ReceivedLine) actions.ReceiveInput {
	return actions.ReceiveInput{Lines: lines}
}

type batchState struct {
	Stock   int64
	Batches int64
	Lines   int64
	Ledger  int64
	Posted  int64
}

func stateOf(t *testing.T, ctx context.Context, order int64) batchState {
	t.Helper()
	s, err := db.SelectOne[batchState](ctx, `select (select sum(p.stock)::bigint from products p join receipt_order_lines l on l.product_id=p.id where l.order_id=?) as stock,(select count(*) from receipt_order_batches where order_id=?) as batches,(select count(*) from receipt_order_batch_lines x join receipt_order_batches b on b.id=x.batch_id where b.order_id=?) as lines,(select count(*) from stock_receipts where receipt_order_id=?) as ledger,(select coalesce(sum(quantity),0)::bigint from stock_receipts where receipt_order_id=?) as posted`, order, order, order, order, order)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestReceiptBatchesTrackProgressAndReplayOriginalResult(t *testing.T) {
	ctx, actor, supplier, products, location := orderFixture(t)
	order, err := actions.CreateReceiptOrder(ctx, actor, "batch-order-001", expectedInput(supplier, products))
	if err != nil {
		t.Fatal(err)
	}
	if order.ReceiptStatus != "not_received" || order.RemainingQuantity != "15" || order.Lines[0].RemainingQuantity != 5 || order.Lines[0].ReceivedQuantity != nil {
		t.Fatalf("未收狀態錯誤：%+v", order)
	}
	a, b, c := order.Lines[0].ID, order.Lines[1].ID, order.Lines[2].ID
	// 送出順序與商品順序相反，結果仍應依商品排序。
	input := batchInput(received(b, 2, location, "item_damaged"), received(a, 3, location, "good"))
	first, err := actions.ReceiveBatch(ctx, actor, order.ID, "batch-key-001", input)
	if err != nil {
		t.Fatal(err)
	}
	if first.Sequence != 1 || first.ReceiptStatus != "partial" || first.BatchQuantity != "5" || first.ExpectedQuantity != "15" || first.ReceivedQuantity != "5" || first.RemainingQuantity != "10" || len(first.Lines) != 3 || !strings.HasPrefix(first.Number, "GRN-") {
		t.Fatalf("第一批錯誤：%+v", first)
	}
	if l := first.Lines[0]; l.LineID != a || l.BatchQuantity != 3 || l.ReceivedQuantity != 3 || l.RemainingQuantity != 2 || *l.StockAfter != 13 {
		t.Fatalf("良品錯誤：%+v", l)
	}
	if l := first.Lines[1]; l.BatchQuantity != 2 || l.RemainingQuantity != 3 || *l.StockAfter != 10 {
		t.Fatalf("品項損壞應計入已收但不入可用庫存：%+v", l)
	}
	if l := first.Lines[2]; l.LineID != c || l.BatchQuantity != 0 || l.RemainingQuantity != 5 || l.LocationID != nil || l.StockAfter != nil {
		t.Fatalf("本批沒有的品項錯誤：%+v", l)
	}
	partial, err := actions.FindOrder(ctx, order.ID)
	if err != nil || partial.Status != "pending" || partial.ReceiptStatus != "partial" || partial.ReceivedQuantity != "5" || partial.RemainingQuantity != "10" || partial.ReceivedAt != nil || partial.Lines[2].ReceivedQuantity != nil {
		t.Fatalf("部分到貨狀態錯誤：%+v %v", partial, err)
	}

	second, err := actions.ReceiveBatch(ctx, actor, order.ID, "batch-key-002", batchInput(received(a, 2, location, "box_damaged"), received(b, 3, location, "good"), received(c, 5, location, "good")))
	if err != nil {
		t.Fatal(err)
	}
	if second.Sequence != 2 || second.ReceiptStatus != "received" || second.RemainingQuantity != "0" || *second.Lines[0].StockAfter != 15 || *second.Lines[1].StockAfter != 13 || *second.Lines[2].StockAfter != 15 {
		t.Fatalf("第二批錯誤：%+v", second)
	}
	done, err := actions.FindOrder(ctx, order.ID)
	if err != nil || done.Status != "received" || done.ReceiptStatus != "received" || done.RemainingQuantity != "0" || done.ReceivedAt == nil {
		t.Fatalf("收完狀態錯誤：%+v %v", done, err)
	}

	// 單據收完後重送第一批，仍應回當時的結果且不再入帳；品項順序不同視為同內容。
	before := stateOf(t, ctx, order.ID)
	replay, err := actions.ReceiveBatch(ctx, actor, order.ID, "batch-key-001", batchInput(input.Lines[1], input.Lines[0]))
	if err != nil || !reflect.DeepEqual(first, replay) {
		t.Fatalf("重送結果不同：%+v %+v %v", first, replay, err)
	}
	if after := stateOf(t, ctx, order.ID); after != before || after != (batchState{Stock: 43, Batches: 2, Lines: 5, Ledger: 4, Posted: 13}) {
		t.Fatalf("重送後資料改變或入帳錯誤：%+v %+v", before, after)
	}
	if _, err := actions.ReceiveBatch(ctx, actor, order.ID, "batch-key-003", batchInput(received(a, 1, location, "good"))); !errors.Is(err, actions.ErrOrderClosed) {
		t.Fatalf("收完後不可再收：%v", err)
	}
	history, err := actions.ReceiptBatches(ctx, order.ID)
	if err != nil || !reflect.DeepEqual(history, []actions.ReceiptBatch{first, second}) {
		t.Fatalf("批次紀錄與原結果不同：%+v %v", history, err)
	}
}

func TestReceiptBatchConflictOverReceiptAndInvalidInputLeaveNoTrace(t *testing.T) {
	ctx, actor, supplier, products, location := orderFixture(t)
	order, err := actions.CreateReceiptOrder(ctx, actor, "batch-order-002", expectedInput(supplier, products[:2]))
	if err != nil {
		t.Fatal(err)
	}
	other, err := actions.CreateReceiptOrder(ctx, actor, "batch-order-003", expectedInput(supplier, products[:2]))
	if err != nil {
		t.Fatal(err)
	}
	a, b := order.Lines[0].ID, order.Lines[1].ID
	if _, err := actions.ReceiveBatch(ctx, actor, order.ID, "batch-key-010", batchInput(received(a, 3, location, "good"))); err != nil {
		t.Fatal(err)
	}
	before := stateOf(t, ctx, order.ID)
	for name, tc := range map[string]struct {
		order int64
		key   string
		input actions.ReceiveInput
		want  error
	}{
		"同鍵不同數量": {order.ID, "batch-key-010", batchInput(received(a, 2, location, "good")), actions.ErrReceiptConflict},
		"同鍵不同品況": {order.ID, "batch-key-010", batchInput(received(a, 3, location, "box_damaged")), actions.ErrReceiptConflict},
		"同鍵不同儲位": {order.ID, "batch-key-010", batchInput(received(a, 3, location+1, "good")), actions.ErrReceiptConflict},
		"同鍵多品項":  {order.ID, "batch-key-010", batchInput(received(a, 3, location, "good"), received(b, 1, location, "good")), actions.ErrReceiptConflict},
		"同鍵不同單據": {other.ID, "batch-key-010", batchInput(received(a, 3, location, "good")), actions.ErrReceiptConflict},
		"累計超收":   {order.ID, "batch-key-011", batchInput(received(b, 5, location, "good"), received(a, 3, location, "good")), actions.ErrOverReceipt},
		"零數量":    {order.ID, "batch-key-011", batchInput(received(a, 0, location, "good")), actions.ErrOrderInput},
		"負數量":    {order.ID, "batch-key-011", batchInput(received(a, -1, location, "good")), actions.ErrOrderInput},
		"缺數量":    {order.ID, "batch-key-011", batchInput(actions.ReceivedLine{LineID: a, LocationID: location, Condition: "good"}), actions.ErrOrderInput},
		"不明品況":   {order.ID, "batch-key-011", batchInput(received(a, 1, location, "lost")), actions.ErrOrderInput},
		"沒有品項":   {order.ID, "batch-key-011", batchInput(), actions.ErrOrderInput},
		"品項重複":   {order.ID, "batch-key-011", batchInput(received(a, 1, location, "good"), received(a, 1, location, "good")), actions.ErrOrderInput},
		"別張單的品項": {order.ID, "batch-key-011", batchInput(received(b, 1, location, "good"), received(other.Lines[0].ID, 1, location, "good")), actions.ErrOrderInput},
		"儲位不存在":  {order.ID, "batch-key-011", batchInput(received(a, 1, location, "good"), received(b, 1, location+999, "good")), actions.ErrOrderNotFound},
		"單據不存在":  {other.ID + 999, "batch-key-011", batchInput(received(a, 1, location, "good")), actions.ErrOrderNotFound},
		"鍵太短":    {order.ID, "short", batchInput(received(a, 1, location, "good")), actions.ErrReceiptKey},
		"鍵前後空白":  {order.ID, " batch-key-011", batchInput(received(a, 1, location, "good")), actions.ErrReceiptKey},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := actions.ReceiveBatch(ctx, actor, tc.order, tc.key, tc.input); !errors.Is(err, tc.want) {
				t.Fatalf("預期 %v，實際 %v", tc.want, err)
			}
			if after := stateOf(t, ctx, order.ID); after != before {
				t.Fatalf("失敗後資料改變：%+v %+v", before, after)
			}
		})
	}
}

func TestReceiptBatchFailureRollsBackAndRecordsAreImmutable(t *testing.T) {
	ctx, actor, supplier, products, location := orderFixture(t)
	order, err := actions.CreateReceiptOrder(ctx, actor, "batch-order-004", expectedInput(supplier, products[:2]))
	if err != nil {
		t.Fatal(err)
	}
	input := batchInput(received(order.Lines[0].ID, 2, location, "good"), received(order.Lines[1].ID, 2, location, "good"))
	if _, err := db.Exec(ctx, fmt.Sprintf("alter table stock_receipts add constraint injected_batch_failure check(product_id<>%d)", products[1])); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ReceiveBatch(ctx, actor, order.ID, "batch-key-020", input); err == nil {
		t.Fatal("預期第二項流水寫入失敗")
	}
	if state := stateOf(t, ctx, order.ID); state != (batchState{Stock: 20}) {
		t.Fatalf("未完整回滾：%+v", state)
	}
	if found, err := actions.FindOrder(ctx, order.ID); err != nil || found.ReceiptStatus != "not_received" || found.Lines[0].ReceivedQuantity != nil {
		t.Fatalf("單據未回滾：%+v %v", found, err)
	}
	if _, err := db.Exec(ctx, "alter table stock_receipts drop constraint injected_batch_failure"); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ReceiveBatch(ctx, actor, order.ID, "batch-key-020", input); err != nil {
		t.Fatalf("失敗的鍵應可用原內容重試：%v", err)
	}
	for _, query := range []string{"update receipt_order_batches set completed=true", "update receipt_order_batch_lines set quantity=1"} {
		err := db.Transaction(ctx, func(ctx context.Context) error { _, err := db.Exec(ctx, query); return err })
		if err == nil || !strings.Contains(err.Error(), "immutable") {
			t.Fatalf("批次紀錄不應可修改：%s %v", query, err)
		}
	}
}

func TestWholeOrderReceivingRecordsOneBatchAndRejectsBatchedOrder(t *testing.T) {
	ctx, actor, supplier, products, location := orderFixture(t)
	whole, err := actions.CreateReceiptOrder(ctx, actor, "batch-order-005", expectedInput(supplier, products[:2]))
	if err != nil {
		t.Fatal(err)
	}
	// 既有行為：整張點收可以短收、超收並直接結單。
	input := batchInput(received(whole.Lines[0].ID, 7, location, "good"), received(whole.Lines[1].ID, 0, location, "good"))
	result, err := actions.ReceiveReceiptOrder(ctx, actor, whole.ID, input)
	if err != nil || result.Status != "received" || result.ReceiptStatus != "received" || result.RemainingQuantity != "0" || result.Lines[1].RemainingQuantity != 0 {
		t.Fatalf("整張點收錯誤：%+v %v", result, err)
	}
	history, err := actions.ReceiptBatches(ctx, whole.ID)
	if err != nil || len(history) != 1 || history[0].ReceiptStatus != "received" || history[0].ReceivedQuantity != "7" || history[0].RemainingQuantity != "0" || history[0].Lines[1].LocationID == nil {
		t.Fatalf("整張點收應留下一批紀錄：%+v %v", history, err)
	}
	if _, err := actions.ReceiveBatch(ctx, actor, whole.ID, "batch-key-030", batchInput(received(whole.Lines[1].ID, 1, location, "good"))); !errors.Is(err, actions.ErrOrderClosed) {
		t.Fatalf("短收結單後不可再分批：%v", err)
	}

	split, err := actions.CreateReceiptOrder(ctx, actor, "batch-order-006", expectedInput(supplier, products[:1]))
	if err != nil {
		t.Fatal(err)
	}
	full := batchInput(received(split.Lines[0].ID, 5, location, "good"))
	for i, quantity := range []int64{2, 3} {
		if _, err := actions.ReceiveBatch(ctx, actor, split.ID, fmt.Sprintf("batch-key-04%d", i), batchInput(received(split.Lines[0].ID, quantity, location, "good"))); err != nil {
			t.Fatal(err)
		}
		before := stateOf(t, ctx, split.ID)
		// 第二輪單據已收完且累計相同，也不可假裝整張點收成功。
		if _, err := actions.ReceiveReceiptOrder(ctx, actor, split.ID, full); !errors.Is(err, actions.ErrOrderHasBatches) {
			t.Fatalf("分批單不可再整張點收：%v", err)
		}
		if after := stateOf(t, ctx, split.ID); after != before {
			t.Fatalf("拒絕後資料改變：%+v %+v", before, after)
		}
	}
}

func TestReceiptBatchMigrationKeepsLegacyOrders(t *testing.T) {
	ctx, actor, supplier, products, location := orderFixture(t)
	for _, query := range []string{"drop table receipt_order_batch_lines", "drop table receipt_order_batches"} {
		if _, err := db.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	legacy := func(key, status string) int64 {
		row, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into receipt_orders(number,user_id,supplier_id,idempotency_key,status,received_by,received_at) values (?,?,?,?,?,case when ?='received' then ?::bigint end,case when ?='received' then '2026-12-10 03:00:00+00'::timestamptz end) returning id", key, actor, supplier, key, status, status, actor, status)
		if err != nil {
			t.Fatal(err)
		}
		return row.ID
	}
	done, open, broken := legacy("legacy-received", "received"), legacy("legacy-pending", "pending"), legacy("legacy-without-details", "received")
	for i, quantity := range []int64{4, 0} {
		if _, err := db.Exec(ctx, "insert into receipt_order_lines(order_id,product_id,expected_quantity,received_quantity,location_id,condition,stock_after) values (?,?,5,?,?,'good',?)", done, products[i], quantity, location, 10+quantity); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []int64{open, broken} {
		if _, err := db.Exec(ctx, "insert into receipt_order_lines(order_id,product_id,expected_quantity) values (?,?,5)", id, products[0]); err != nil {
			t.Fatal(err)
		}
	}
	ran := false
	for _, m := range migrations.All {
		if m.Name == "2026_12_23_000043_create_receipt_batches" {
			ran = true
			if err := db.Transaction(ctx, m.Run); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !ran {
		t.Fatal("找不到分批收貨 migration")
	}
	if state := stateOf(t, ctx, done); state != (batchState{Stock: 20, Batches: 1, Lines: 2}) {
		t.Fatalf("補建批次不應改變庫存或流水：%+v", state)
	}
	history, err := actions.ReceiptBatches(ctx, done)
	if err != nil || len(history) != 1 || history[0].Number[:12] != "GRN-20261210" || history[0].ReceivedBy != actor || history[0].ReceivedQuantity != "4" || history[0].RemainingQuantity != "0" || *history[0].Lines[0].StockAfter != 14 {
		t.Fatalf("舊單批次錯誤：%+v %v", history, err)
	}
	order, err := actions.FindOrder(ctx, done)
	if err != nil || order.ReceiptStatus != "received" || order.RemainingQuantity != "0" {
		t.Fatalf("已收舊單錯誤：%+v %v", order, err)
	}
	replay := batchInput(received(order.Lines[0].ID, 4, location, "good"), received(order.Lines[1].ID, 0, location, "good"))
	if _, err := actions.ReceiveReceiptOrder(ctx, actor, done, replay); err != nil {
		t.Fatalf("已收舊單以原內容重送應成功：%v", err)
	}
	if _, err := actions.ReceiveBatch(ctx, actor, done, "legacy-batch-1", batchInput(received(order.Lines[0].ID, 1, location, "good"))); !errors.Is(err, actions.ErrOrderClosed) {
		t.Fatal(err)
	}
	if history, err := actions.ReceiptBatches(ctx, broken); err != nil || len(history) != 0 {
		t.Fatalf("缺少點收明細的舊單不應捏造批次：%+v %v", history, err)
	}
	order, err = actions.FindOrder(ctx, open)
	if err != nil || order.ReceiptStatus != "not_received" || order.RemainingQuantity != "5" {
		t.Fatalf("未收舊單錯誤：%+v %v", order, err)
	}
	if batch, err := actions.ReceiveBatch(ctx, actor, open, "legacy-batch-2", batchInput(received(order.Lines[0].ID, 2, location, "good"))); err != nil || batch.Sequence != 1 || batch.RemainingQuantity != "3" {
		t.Fatalf("未收舊單應可分批：%+v %v", batch, err)
	}
}

func TestReceiptBatchHTTPAuthorizationErrorsAndOverview(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.GetJSON("/api/receipt-orders/1/batches").AssertStatus(401)
	client.PostJSON("/api/receipt-orders/1/batches", map[string]any{}).AssertStatus(401)
	if err := commands.SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	user, viewer := client.Create(factories.User), client.Create(factories.User)
	if _, err := db.Exec(ctx, "update users set inventory_role='operator' where id=?", user.ID); err != nil {
		t.Fatal(err)
	}
	missing, err := db.SelectOne[struct{ Count int64 }](ctx, "select count(*) as count from receipt_orders o where (o.status='received')<>exists(select 1 from receipt_order_batches b where b.order_id=o.id and b.completed)")
	if err != nil || missing.Count != 0 {
		t.Fatalf("示範單據與批次不一致：%+v %v", missing, err)
	}
	target, err := db.SelectOne[struct {
		ID, Location, Line, Product, Expected int64
	}](ctx, "select o.id,(select min(id) from storage_locations) as location,l.id as line,l.product_id as product,l.expected_quantity as expected from receipt_orders o join receipt_order_lines l on l.order_id=o.id where o.status='pending' order by l.id limit 1")
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/receipt-orders/%d/batches", target.ID)
	inTransit := func() int64 {
		row, err := db.SelectOne[struct{ Quantity int64 }](ctx, "select coalesce(sum(expected_quantity),0)::bigint as quantity from receipt_order_lines l join receipt_orders o on o.id=l.order_id where o.status='pending' and l.product_id=?", target.Product)
		if err != nil {
			t.Fatal(err)
		}
		return row.Quantity
	}()
	reader := client.ActingAs(&viewer).WithHeader("Idempotency-Key", "http-batch-001")
	input := batchInput(received(target.Line, 2, target.Location, "good"))
	reader.PostJSON(path, input).AssertStatus(403)
	reader.GetJSON(path).AssertOK().AssertJSONCount("data", 0)
	reader.GetJSON("/api/receipt-orders/999999/batches").AssertStatus(404)

	writer := client.ActingAs(&user)
	writer.PostJSON(path, input).AssertStatus(422)
	keyed := writer.WithHeader("Idempotency-Key", "http-batch-001")
	keyed.PostJSON("/api/receipt-orders/999999/batches", input).AssertStatus(404)
	keyed.PostJSON(path, batchInput()).AssertStatus(422)
	first := keyed.PostJSON(path, input).AssertOK().AssertJSONPath("data.receipt_status", "partial").AssertJSONPath("data.batch_quantity", "2").JSON[map[string]any]()
	if replay := keyed.PostJSON(path, input).AssertOK().JSON[map[string]any](); !reflect.DeepEqual(first, replay) {
		t.Fatalf("HTTP 重送結果不同：%v %v", first, replay)
	}
	keyed.PostJSON(path, batchInput(received(target.Line, 1, target.Location, "good"))).AssertStatus(409)
	writer.WithHeader("Idempotency-Key", "http-batch-002").PostJSON(path, batchInput(received(target.Line, target.Expected-1, target.Location, "good"))).AssertStatus(409)
	reader.GetJSON(path).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.sequence", 1)
	reader.GetJSON(fmt.Sprintf("/api/receipt-orders/%d", target.ID)).AssertOK().AssertJSONPath("data.status", "pending").AssertJSONPath("data.receipt_status", "partial").AssertJSONPath("data.received_quantity", "2")

	overview := reader.GetJSON("/api/inventory-overview?limit=100").AssertOK().JSON[struct {
		Data []struct {
			ID        int64  `json:"id"`
			InTransit string `json:"in_transit"`
		} `json:"data"`
	}]()
	for _, product := range overview.Data {
		if product.ID == target.Product {
			if product.InTransit != fmt.Sprint(inTransit-2) {
				t.Fatalf("在途應扣掉已收數量：%s，預期 %d", product.InTransit, inTransit-2)
			}
			return
		}
	}
	t.Fatal("庫存總覽找不到商品")
}

func TestOpenAPIReceiptBatchSchemas(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas map[string]struct {
				Required   []string                   `json:"required"`
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]any{"Order": actions.Order{}, "OrderLine": actions.OrderLine{}, "ReceiptBatch": actions.ReceiptBatch{}, "ReceiptBatchLine": actions.ReceiptBatchLine{}} {
		schema, typ := spec.Components.Schemas[name], reflect.TypeOf(value)
		required := map[string]bool{}
		for _, field := range schema.Required {
			required[field] = true
		}
		if len(schema.Properties) != typ.NumField() {
			t.Errorf("%s 欄位數量不一致：規格 %d，實作 %d", name, len(schema.Properties), typ.NumField())
		}
		for i := range typ.NumField() {
			tag := typ.Field(i).Tag.Get("json")
			field := strings.Split(tag, ",")[0]
			if _, ok := schema.Properties[field]; !ok || required[field] == strings.Contains(tag, "omitempty") {
				t.Errorf("%s.%s 規格與實作不一致", name, field)
			}
		}
	}
}
