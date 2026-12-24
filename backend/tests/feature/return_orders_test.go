package feature_test

import (
	"app/actions"
	"app/database/factories"
	"app/tests"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"reflect"
	"testing"
	"time"
)

type returnFixtureData struct {
	ctx      context.Context
	actor    int64
	supplier int64
	products []int64
	location int64
	receipt  actions.Order
}

// returnFixture 建立三項商品（庫存各 10），並把其中一張入庫單點收完成（每項收 5）。
func returnFixture(t *testing.T) returnFixtureData {
	t.Helper()
	ctx, actor, supplier, products, location := orderFixture(t)
	order, err := actions.CreateReceiptOrder(ctx, actor, "return-fixture-001", expectedInput(supplier, products))
	if err != nil {
		t.Fatal(err)
	}
	quantity := int64(5)
	input := actions.ReceiveInput{}
	for _, l := range order.Lines {
		input.Lines = append(input.Lines, actions.ReceivedLine{LineID: l.ID, ReceivedQuantity: &quantity, LocationID: location, Condition: "good"})
	}
	received, err := actions.ReceiveReceiptOrder(ctx, actor, order.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	return returnFixtureData{ctx, actor, supplier, products, location, received}
}

func supplierReturn(f returnFixtureData, lines ...actions.ReturnLineInput) actions.ReturnInput {
	original := f.receipt.ID
	return actions.ReturnInput{Kind: "supplier", SupplierID: f.supplier, ReceiptOrderID: &original, PickupMethod: "供應商到倉取件", Lines: lines}
}

func stockOf(t *testing.T, ctx context.Context, product int64) int64 {
	t.Helper()
	row, err := db.SelectOne[struct{ Stock int64 }](ctx, "select stock from products where id=?", product)
	if err != nil {
		t.Fatal(err)
	}
	return row.Stock
}

func TestSupplierReturnDeductsStockKeepsDirectAndReplays(t *testing.T) {
	f := returnFixture(t)
	input := supplierReturn(f,
		actions.ReturnLineInput{ProductID: f.products[0], Quantity: 3, Reason: "box_damaged", Amount: 900},
		actions.ReturnLineInput{ProductID: f.products[1], Quantity: 2, Reason: "oversent"},
	)
	first, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-key-0001", input)
	if err != nil {
		t.Fatal(err)
	}
	if first.Kind != "supplier" || first.Number[:4] != "RTV-" || first.TotalQuantity != "5" || first.TotalAmount != "900" || first.ReceiptOrderNumber != f.receipt.Number {
		t.Fatalf("退貨單內容錯誤：%+v", first)
	}
	if first.Lines[0].Disposition != "deducted" || first.Lines[0].StockDelta != -3 || first.Lines[0].StockAfter != 12 || first.Lines[1].Disposition != "direct" || first.Lines[1].StockDelta != 0 {
		t.Fatalf("品項庫存處理錯誤：%+v", first.Lines)
	}
	if stockOf(t, f.ctx, f.products[0]) != 12 || stockOf(t, f.ctx, f.products[1]) != 15 {
		t.Fatal("只有扣庫存的品項應減少庫存")
	}
	replay, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-key-0001", input)
	if err != nil || !reflect.DeepEqual(first, replay) || stockOf(t, f.ctx, f.products[0]) != 12 {
		t.Fatalf("重送應回原單且不重複扣庫存：%v", err)
	}
	input.Note = "不同內容"
	if _, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-key-0001", input); !errors.Is(err, actions.ErrReceiptConflict) {
		t.Fatal(err)
	}
}

func TestSupplierReturnRejectsOverStockAndOverOriginalWithoutChanges(t *testing.T) {
	f := returnFixture(t)
	line := func(product, quantity int64) actions.ReturnLineInput {
		return actions.ReturnLineInput{ProductID: product, Quantity: quantity, Reason: "quality_defect"}
	}
	// 原單每項收 5；第二筆累計 6 件超過原進貨量。
	if _, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-key-0002", supplierReturn(f, line(f.products[0], 4))); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-key-0003", supplierReturn(f, line(f.products[1], 1), line(f.products[0], 2))); !errors.Is(err, actions.ErrReturnExceedsOriginal) {
		t.Fatalf("應擋下超過原進貨數量：%v", err)
	}
	if stockOf(t, f.ctx, f.products[1]) != 15 {
		t.Fatal("被拒絕的單據不應扣任何品項庫存")
	}
	// 不指定原單時改以現有庫存為上限。
	free := actions.ReturnInput{Kind: "supplier", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{line(f.products[2], 16)}}
	if _, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-key-0004", free); !errors.Is(err, actions.ErrReturnExceedsStock) {
		t.Fatalf("應擋下超過現有庫存：%v", err)
	}
	free.Lines[0].Quantity = 15
	if _, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-key-0005", free); err != nil {
		t.Fatal(err)
	}
	if stockOf(t, f.ctx, f.products[2]) != 0 {
		t.Fatal("全數退回後庫存應為 0")
	}
	count, err := db.SelectOne[struct{ N int64 }](f.ctx, "select count(*) as n from return_orders")
	if err != nil || count.N != 2 {
		t.Fatalf("失敗的單據不應留下資料：%+v %v", count, err)
	}
}

// 多送未入帳、不動庫存：不佔用已點收的可退額度，也不受該額度限制。
func TestOversentReturnDoesNotConsumeReceivedQuota(t *testing.T) {
	f := returnFixture(t)
	product, other := f.products[0], f.products[1]
	line := func(product, quantity int64, reason string) actions.ReturnLineInput {
		return actions.ReturnLineInput{ProductID: product, Quantity: quantity, Reason: reason}
	}
	create := func(key string, lines ...actions.ReturnLineInput) error {
		_, err := actions.CreateReturnOrder(f.ctx, f.actor, key, supplierReturn(f, lines...))
		return err
	}
	expect := func(step string, wantProduct, wantOther int64) {
		t.Helper()
		if a, b := stockOf(t, f.ctx, product), stockOf(t, f.ctx, other); a != wantProduct || b != wantOther {
			t.Fatalf("%s：庫存應為 %d、%d，實際 %d、%d", step, wantProduct, wantOther, a, b)
		}
	}
	if err := create("return-quota-001", line(product, 2, "oversent")); err != nil {
		t.Fatal(err)
	}
	expect("多送退回不動庫存", 15, 15)
	// 同一張單混合兩種原因：多送數量超過已點收的 5 件，已入帳品項剛好退滿 5 件。
	if err := create("return-quota-002", line(product, 5, "quality_defect"), line(other, 6, "oversent")); err != nil {
		t.Fatalf("多送不應佔用已點收額度：%v", err)
	}
	expect("只扣已入帳的品項", 10, 15)
	// 額度用完後，已入帳退貨仍要擋下，且同單的多送品項一併取消。
	for i, reason := range []string{"box_damaged", "quality_defect", "other"} {
		if err := create(fmt.Sprintf("return-quota-01%d", i), line(product, 1, reason), line(other, 1, "oversent")); !errors.Is(err, actions.ErrReturnExceedsOriginal) {
			t.Fatalf("%s 超過已點收數量應拒絕：%v", reason, err)
		}
	}
	if err := create("return-quota-003", line(product, 1, "oversent"), line(other, 6, "other")); !errors.Is(err, actions.ErrReturnExceedsOriginal) {
		t.Fatalf("多送不可放寬其他品項的上限：%v", err)
	}
	if err := create("return-quota-004", line(product, 1, "oversent"), line(other, 5, "other")); err != nil {
		t.Fatal(err)
	}
	expect("另一品項退滿", 10, 10)
	// 同商品兩種原因不可寫在同一張單，避免數量歸屬不清。
	if err := create("return-quota-005", line(f.products[2], 1, "oversent"), line(f.products[2], 1, "other")); !errors.Is(err, actions.ErrReturnInput) {
		t.Fatalf("同商品重複應拒絕：%v", err)
	}
	count, err := db.SelectOne[struct{ N int64 }](f.ctx, "select count(*) as n from return_orders")
	if err != nil || count.N != 3 {
		t.Fatalf("被拒絕的單據不應留下資料：%+v %v", count, err)
	}
}

// 點收為品項損壞的商品沒有加入可用庫存，退回時不可再扣到良品。
func TestDamagedReceiptReturnKeepsGoodStock(t *testing.T) {
	ctx, actor, supplier, products, location := orderFixture(t)
	order, err := actions.CreateReceiptOrder(ctx, actor, "return-damaged-fixture", expectedInput(supplier, products))
	if err != nil {
		t.Fatal(err)
	}
	quantity := int64(5)
	conditions := map[int64]string{products[0]: "item_damaged", products[1]: "good", products[2]: "box_damaged"}
	received := actions.ReceiveInput{}
	for _, l := range order.Lines {
		received.Lines = append(received.Lines, actions.ReceivedLine{LineID: l.ID, ReceivedQuantity: &quantity, LocationID: location, Condition: conditions[l.ProductID]})
	}
	order, err = actions.ReceiveReceiptOrder(ctx, actor, order.ID, received)
	if err != nil {
		t.Fatal(err)
	}
	f := returnFixtureData{ctx, actor, supplier, products, location, order}
	line := func(product, quantity int64, reason string) actions.ReturnLineInput {
		return actions.ReturnLineInput{ProductID: product, Quantity: quantity, Reason: reason}
	}
	expect := func(step string, want ...int64) {
		t.Helper()
		for i, product := range products {
			if got := stockOf(t, ctx, product); got != want[i] {
				t.Fatalf("%s：第 %d 項庫存應為 %d，實際 %d", step, i, want[i], got)
			}
		}
	}
	expect("點收後", 10, 15, 15)
	input := supplierReturn(f, line(products[0], 2, "quality_defect"), line(products[1], 2, "quality_defect"), line(products[2], 2, "box_damaged"))
	first, err := actions.CreateReturnOrder(ctx, actor, "return-damaged-001", input)
	if err != nil {
		t.Fatal(err)
	}
	expect("只扣已入帳的品項", 10, 13, 13)
	if l := first.Lines[0]; l.Disposition != "direct" || l.StockDelta != 0 || l.StockAfter != 10 {
		t.Fatalf("未入帳的損壞品應直接退回：%+v", l)
	}
	for _, l := range first.Lines[1:] {
		if l.Disposition != "deducted" || l.StockDelta != -2 || l.StockAfter != 13 {
			t.Fatalf("已入帳的品項應照常扣庫存：%+v", l)
		}
	}
	replay, err := actions.CreateReturnOrder(ctx, actor, "return-damaged-001", input)
	if err != nil || !reflect.DeepEqual(first, replay) {
		t.Fatalf("重送應回原單：%v", err)
	}
	expect("重送後", 10, 13, 13)
	// 多送不佔損壞品的可退數量；損壞品累計不可超過點收數量。
	if _, err := actions.CreateReturnOrder(ctx, actor, "return-damaged-002", supplierReturn(f, line(products[0], 9, "oversent"))); err != nil {
		t.Fatal(err)
	}
	for key, lines := range map[string][]actions.ReturnLineInput{
		"return-damaged-003": {line(products[0], 4, "box_damaged"), line(products[1], 1, "other")},
		"return-damaged-004": {line(products[0], 3, "other"), line(products[1], 4, "other")},
	} {
		if _, err := actions.CreateReturnOrder(ctx, actor, key, supplierReturn(f, lines...)); !errors.Is(err, actions.ErrReturnExceedsOriginal) {
			t.Fatalf("任一品項累計超過點收數量時整張應拒絕：%v", err)
		}
	}
	expect("被拒絕的單據不動庫存", 10, 13, 13)
	if _, err := db.Exec(ctx, "update products set stock=0 where id=?", products[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.CreateReturnOrder(ctx, actor, "return-damaged-005", supplierReturn(f, line(products[0], 3, "other"))); err != nil {
		t.Fatalf("沒有良品庫存時仍可退回損壞品：%v", err)
	}
	expect("損壞品退滿", 0, 13, 13)
	count, err := db.SelectOne[struct{ N int64 }](ctx, "select count(*) as n from return_orders")
	if err != nil || count.N != 3 {
		t.Fatalf("被拒絕的單據不應留下資料：%+v %v", count, err)
	}
}

func TestSupplierReturnRejectsBadReferences(t *testing.T) {
	f := returnFixture(t)
	good := actions.ReturnLineInput{ProductID: f.products[0], Quantity: 1, Reason: "other"}
	other, err := db.SelectOne[struct{ ID int64 }](f.ctx, "insert into suppliers(code,name) values ('other-supplier','另一家供應商') returning id")
	if err != nil {
		t.Fatal(err)
	}
	pending, err := actions.CreateReceiptOrder(f.ctx, f.actor, "return-pending-01", expectedInput(f.supplier, f.products[:1]))
	if err != nil {
		t.Fatal(err)
	}
	missing := int64(999999)
	unrelated, err := db.SelectOne[struct{ ID int64 }](f.ctx, "insert into products(sku,name,stock) values ('unrelated','不在原單的商品',10) returning id")
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		input actions.ReturnInput
		want  error
	}{
		"供應商不存在":   {actions.ReturnInput{Kind: "supplier", SupplierID: missing, Lines: []actions.ReturnLineInput{good}}, actions.ErrReturnNotFound},
		"原單不存在":    {actions.ReturnInput{Kind: "supplier", SupplierID: f.supplier, ReceiptOrderID: &missing, Lines: []actions.ReturnLineInput{good}}, actions.ErrReturnNotFound},
		"供應商與原單不符": {actions.ReturnInput{Kind: "supplier", SupplierID: other.ID, ReceiptOrderID: &f.receipt.ID, Lines: []actions.ReturnLineInput{good}}, actions.ErrReturnInput},
		"原單尚未點收":   {actions.ReturnInput{Kind: "supplier", SupplierID: f.supplier, ReceiptOrderID: &pending.ID, Lines: []actions.ReturnLineInput{good}}, actions.ErrReturnInput},
		"品項不在原單":   {supplierReturn(f, actions.ReturnLineInput{ProductID: unrelated.ID, Quantity: 1, Reason: "other"}), actions.ErrReturnInput},
		"商品不存在":    {actions.ReturnInput{Kind: "supplier", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{{ProductID: missing, Quantity: 1, Reason: "other"}}}, actions.ErrReturnNotFound},
		"儲位不存在":    {actions.ReturnInput{Kind: "supplier", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{{ProductID: f.products[0], Quantity: 1, Reason: "other", LocationID: &missing}}}, actions.ErrReturnNotFound},
	} {
		if _, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-ref-key-"+fmt.Sprint(len(name)), tc.input); !errors.Is(err, tc.want) {
			t.Errorf("%s：預期 %v，實際 %v", name, tc.want, err)
		}
	}
}

func TestReturnInputValidationAndPermission(t *testing.T) {
	f := returnFixture(t)
	line := actions.ReturnLineInput{ProductID: f.products[0], Quantity: 1, Reason: "other"}
	cases := map[string]actions.ReturnInput{
		"種類不合法":     {Kind: "other", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{line}},
		"沒有品項":      {Kind: "supplier", SupplierID: f.supplier},
		"供應商退貨缺供應商": {Kind: "supplier", Lines: []actions.ReturnLineInput{line}},
		"客戶退回缺客戶":   {Kind: "customer", Lines: []actions.ReturnLineInput{{ProductID: f.products[0], Quantity: 1, Reason: "scrap"}}},
		"客戶退回帶供應商":  {Kind: "customer", CustomerName: "王小姐", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{{ProductID: f.products[0], Quantity: 1, Reason: "scrap"}}},
		"數量為零":      {Kind: "supplier", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{{ProductID: f.products[0], Reason: "other"}}},
		"原因不屬於該種類":  {Kind: "supplier", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{{ProductID: f.products[0], Quantity: 1, Reason: "resellable"}}},
		"品項重複":      {Kind: "supplier", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{line, line}},
		"金額為負":      {Kind: "supplier", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{{ProductID: f.products[0], Quantity: 1, Reason: "other", Amount: -1}}},
		"可再售沒有儲位":   {Kind: "customer", CustomerName: "王小姐", Lines: []actions.ReturnLineInput{{ProductID: f.products[0], Quantity: 1, Reason: "resellable"}}},
		"出貨日格式錯誤":   {Kind: "customer", CustomerName: "王小姐", OriginalShippedOn: "12/03", Lines: []actions.ReturnLineInput{{ProductID: f.products[0], Quantity: 1, Reason: "scrap"}}},
	}
	i := 0
	for name, input := range cases {
		i++
		if _, err := actions.CreateReturnOrder(f.ctx, f.actor, fmt.Sprintf("return-invalid-%02d", i), input); !errors.Is(err, actions.ErrReturnInput) {
			t.Errorf("%s：預期 ErrReturnInput，實際 %v", name, err)
		}
	}
	valid := actions.ReturnInput{Kind: "supplier", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{line}}
	if _, err := actions.CreateReturnOrder(f.ctx, f.actor, " bad-key ", valid); !errors.Is(err, actions.ErrReceiptKey) {
		t.Fatalf("冪等鍵含空白應拒絕：%v", err)
	}
	if _, err := db.Exec(f.ctx, "update users set inventory_role='viewer' where id=?", f.actor); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-viewer-01", valid); !errors.Is(err, actions.ErrReceiptForbidden) {
		t.Fatalf("檢視者不得建立退貨單：%v", err)
	}
	if stockOf(t, f.ctx, f.products[0]) != 15 {
		t.Fatal("被拒絕後庫存應不變")
	}
}

func TestCustomerReturnDispositionsRestockAndLateRefund(t *testing.T) {
	f := returnFixture(t)
	shipped := time.Now().In(time.FixedZone("Asia/Taipei", 8*3600)).AddDate(0, 0, -10).Format("2006-01-02")
	input := actions.ReturnInput{Kind: "customer", CustomerName: "王小姐", OriginalReference: "SO-2275", OriginalShippedOn: shipped, PickupMethod: "宅配到倉", Lines: []actions.ReturnLineInput{
		{ProductID: f.products[0], Quantity: 2, Reason: "resellable", LocationID: &f.location, Amount: 330},
		{ProductID: f.products[1], Quantity: 1, Reason: "packaging_defect", Amount: 245},
		{ProductID: f.products[2], Quantity: 1, Reason: "scrap", Amount: 85},
	}}
	if _, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-late-0001", input); !errors.Is(err, actions.ErrReturnLateReason) {
		t.Fatalf("超過鑑賞期未填原因應拒絕：%v", err)
	}
	if stockOf(t, f.ctx, f.products[0]) != 15 {
		t.Fatal("被拒絕後庫存應不變")
	}
	input.LateRefundReason = "主任同意瑕疵退款"
	order, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-late-0002", input)
	if err != nil {
		t.Fatal(err)
	}
	if order.Number[:4] != "RMA-" || !order.OverTrialPeriod || order.TotalAmount != "660" || order.OriginalShippedOn == nil || *order.OriginalShippedOn != shipped {
		t.Fatalf("客戶退回內容錯誤：%+v", order)
	}
	want := []struct {
		disposition string
		delta       int64
	}{{"restock", 2}, {"return_to_supplier", 0}, {"scrap", 0}}
	for i, l := range order.Lines {
		if l.Disposition != want[i].disposition || l.StockDelta != want[i].delta {
			t.Fatalf("第 %d 項處理錯誤：%+v", i, l)
		}
	}
	if stockOf(t, f.ctx, f.products[0]) != 17 || stockOf(t, f.ctx, f.products[1]) != 15 || stockOf(t, f.ctx, f.products[2]) != 15 {
		t.Fatal("只有可再售品項應回沖庫存")
	}
	recent := input
	recent.OriginalShippedOn = time.Now().In(time.FixedZone("Asia/Taipei", 8*3600)).Format("2006-01-02")
	recent.LateRefundReason = ""
	if o, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-late-0003", recent); err != nil || o.OverTrialPeriod {
		t.Fatalf("鑑賞期內不需原因：%v", err)
	}
}

func TestReturnRollsBackWhenLineInsertFails(t *testing.T) {
	f := returnFixture(t)
	if _, err := db.Exec(f.ctx, fmt.Sprintf("alter table return_order_lines add constraint injected_return_failure check(product_id<>%d)", f.products[1])); err != nil {
		t.Fatal(err)
	}
	input := actions.ReturnInput{Kind: "supplier", SupplierID: f.supplier, Lines: []actions.ReturnLineInput{
		{ProductID: f.products[0], Quantity: 1, Reason: "other"},
		{ProductID: f.products[1], Quantity: 1, Reason: "other"},
	}}
	if _, err := actions.CreateReturnOrder(f.ctx, f.actor, "return-rollback-1", input); err == nil {
		t.Fatal("預期故障注入使交易失敗")
	}
	state, err := db.SelectOne[struct{ Orders, Lines int64 }](f.ctx, "select (select count(*) from return_orders) as orders,(select count(*) from return_order_lines) as lines")
	if err != nil || state.Orders != 0 || state.Lines != 0 || stockOf(t, f.ctx, f.products[0]) != 15 {
		t.Fatalf("應完整回滾：%+v %v", state, err)
	}
}

func TestReturnOrderHTTPFlow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	anon := client
	for _, path := range []string{"/api/return-orders", "/api/return-orders/1"} {
		anon.GetJSON(path).AssertStatus(401)
	}
	anon.PostJSON("/api/return-orders", map[string]any{}).AssertStatus(401)
	viewer := client.Create(factories.User)
	client.ActingAs(&viewer).WithHeader("Idempotency-Key", "http-return-viewer").PostJSON("/api/return-orders", map[string]any{}).AssertStatus(403)
	client.ActingAs(&viewer).GetJSON("/api/return-orders").AssertOK().AssertJSONPath("counts.all", 0)

	user := client.Create(factories.User)
	if _, err := db.Exec(ctx, "update users set inventory_role='operator' where id=?", user.ID); err != nil {
		t.Fatal(err)
	}
	supplier, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into suppliers(code,name) values ('RET-SUP','退貨合成供應商') returning id")
	if err != nil {
		t.Fatal(err)
	}
	product, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values ('RET-PRODUCT','退貨合成商品',10) returning id")
	if err != nil {
		t.Fatal(err)
	}
	browser := client.ActingAs(&user).WithHeader("Idempotency-Key", "http-return-key-001")
	body := map[string]any{"kind": "supplier", "supplier_id": supplier.ID, "lines": []map[string]any{{"product_id": product.ID, "quantity": 4, "reason": "box_damaged", "amount": 1200}}}
	created := browser.PostJSON("/api/return-orders", body).AssertOK().AssertJSONPath("data.kind", "supplier").AssertJSONPath("data.lines.0.stock_after", "6").AssertJSONPath("data.total_amount", "1200").JSON[struct {
		Data actions.ReturnOrder `json:"data"`
	}]()
	browser.PostJSON("/api/return-orders", body).AssertOK().AssertJSONPath("data.id", created.Data.ID)
	browser.GetJSON("/api/products").AssertOK().AssertJSONPath("data.0.stock", "6")
	body["note"] = "不同內容"
	browser.PostJSON("/api/return-orders", body).AssertStatus(409)
	body["note"] = ""
	body["lines"] = []map[string]any{{"product_id": product.ID, "quantity": 7, "reason": "other"}}
	browser.WithHeader("Idempotency-Key", "http-return-key-002").PostJSON("/api/return-orders", body).AssertStatus(409)
	body["lines"] = []map[string]any{{"product_id": product.ID, "quantity": 0, "reason": "other"}}
	browser.WithHeader("Idempotency-Key", "http-return-key-003").PostJSON("/api/return-orders", body).AssertStatus(422)
	body["lines"] = []map[string]any{{"product_id": 999999, "quantity": 1, "reason": "other"}}
	browser.WithHeader("Idempotency-Key", "http-return-key-004").PostJSON("/api/return-orders", body).AssertStatus(404)

	browser.GetJSON(fmt.Sprintf("/api/return-orders/%d", created.Data.ID)).AssertOK().AssertJSONPath("data.number", created.Data.Number)
	browser.GetJSON("/api/return-orders/999999").AssertStatus(404)
	browser.GetJSON("/api/return-orders?kind=supplier").AssertOK().AssertJSONPath("pagination.total", 1).AssertJSONPath("counts.supplier", 1)
	browser.GetJSON("/api/return-orders?kind=customer").AssertOK().AssertJSONPath("pagination.total", 0)
	for _, query := range []string{"kind=x", "page=0", "limit=101", "supplier_id=0", "sort=random", "date_from=2026-02-30", "date_from=2026-12-12&date_to=2026-01-01"} {
		browser.GetJSON("/api/return-orders?" + query).AssertStatus(422)
	}
}

func TestDemoResetClearsReturnOrders(t *testing.T) {
	password := rand.Text()
	t.Setenv("FLOWERP_DEMO_PASSWORD", password)
	client := tests.New(t, laraveltest.Env(map[string]string{"DATABASE_URL": demoDatabaseURL(t), "FLOWERP_DEMO_MODE": "true"}))
	ctx := client.Context()
	client.Command("inventory:demo-reset").AssertSuccessful()
	actor, err := db.SelectOne[struct{ ID int64 }](ctx, "select id from users where email='operator@test.com'")
	if err != nil {
		t.Fatal(err)
	}
	row, err := db.SelectOne[struct{ SupplierID, ProductID int64 }](ctx, "select supplier_id,id as product_id from products where supplier_id is not null and stock>=2 limit 1")
	if err != nil {
		t.Fatal(err)
	}
	input := actions.ReturnInput{Kind: "supplier", SupplierID: row.SupplierID, Lines: []actions.ReturnLineInput{{ProductID: row.ProductID, Quantity: 1, Reason: "other"}}}
	if _, err := actions.CreateReturnOrder(ctx, actor.ID, "return-reset-001", input); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("return_orders", 1)
	client.Command("inventory:demo-reset").AssertSuccessful()
	client.AssertDatabaseCount("return_orders", 0)
	client.AssertDatabaseCount("return_order_lines", 0)
}
