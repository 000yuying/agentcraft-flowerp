package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"app/actions"
	"app/database/factories"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

type purchaseFixture struct {
	client                           *laraveltest.Client
	creator, approver, viewer, other *laraveltest.Client
	supplier                         int64
	products                         []int64
}

type purchaseResponse struct {
	Data actions.PurchaseOrder `json:"data"`
}

func newPurchaseFixture(t *testing.T) purchaseFixture {
	t.Helper()
	client := tests.New(t)
	ctx := client.Context()
	as := func(role string, ceiling any) *laraveltest.Client {
		user := client.Create(factories.User)
		if _, err := db.Exec(ctx, "update users set inventory_role=?,purchase_approval_limit=? where id=?", role, ceiling, user.ID); err != nil {
			t.Fatal(err)
		}
		return client.ActingAs(&user)
	}
	f := purchaseFixture{client: client, creator: as("operator", nil), approver: as("viewer", 100000), viewer: as("viewer", nil), other: as("operator", nil)}
	supplier, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into suppliers(code,name) values ('PO-SUP','採購供應商') returning id")
	if err != nil {
		t.Fatal(err)
	}
	f.supplier = supplier.ID
	for i := range 2 {
		product, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock,reorder_level) values (?,?,18,40) returning id", fmt.Sprintf("PO-%d", i), "採購商品")
		if err != nil {
			t.Fatal(err)
		}
		f.products = append(f.products, product.ID)
	}
	return f
}

func (f purchaseFixture) input(quantity, price int64) actions.PurchaseOrderInput {
	return actions.PurchaseOrderInput{SupplierID: f.supplier, Lines: []actions.PurchaseLineInput{{ProductID: f.products[0], Quantity: quantity, UnitPrice: &price}}}
}

func (f purchaseFixture) create(key string, input actions.PurchaseOrderInput) actions.PurchaseOrder {
	return f.creator.WithHeader("Idempotency-Key", key).PostJSON("/api/purchase-orders", input).AssertOK().JSON[purchaseResponse]().Data
}

func purchasePath(order actions.PurchaseOrder, action string) string {
	path := fmt.Sprintf("/api/purchase-orders/%d", order.ID)
	if action != "" {
		path += "/" + action
	}
	return path
}

func (f purchaseFixture) submit(order actions.PurchaseOrder) actions.PurchaseOrder {
	return f.creator.PostJSON(purchasePath(order, "submission"), actions.PurchaseDecision{Revision: order.Revision}).AssertOK().JSON[purchaseResponse]().Data
}

func TestPurchaseOrderAuthenticationAndPermissions(t *testing.T) {
	f := newPurchaseFixture(t)
	for _, path := range []string{"/api/purchase-orders", "/api/purchase-orders/1"} {
		f.client.GetJSON(path).AssertStatus(401)
	}
	for _, path := range []string{"/api/purchase-orders", "/api/purchase-orders/1/submission", "/api/purchase-orders/1/approval", "/api/purchase-orders/1/rejection"} {
		f.client.PostJSON(path, map[string]any{}).AssertStatus(401)
	}
	f.client.PutJSON("/api/purchase-orders/1", map[string]any{}).AssertStatus(401)

	f.viewer.WithHeader("Idempotency-Key", "viewer-key-001").PostJSON("/api/purchase-orders", f.input(1, 1)).AssertStatus(403)
	order := f.create("permission-key-001", f.input(1, 1))
	f.viewer.GetJSON("/api/purchase-orders").AssertOK().AssertJSONPath("pagination.total", 1)
	f.viewer.GetJSON(purchasePath(order, "")).AssertOK()
	update := actions.PurchaseOrderUpdate{PurchaseOrderInput: f.input(2, 1), Revision: 1}
	f.viewer.PutJSON(purchasePath(order, ""), update).AssertStatus(403)
	f.other.PutJSON(purchasePath(order, ""), update).AssertStatus(403)
	f.other.PostJSON(purchasePath(order, "submission"), actions.PurchaseDecision{Revision: 1}).AssertStatus(403)

	order = f.submit(order)
	decision := actions.PurchaseDecision{Revision: order.Revision, Reason: "other"}
	for _, action := range []string{"approval", "rejection"} {
		for _, browser := range []*laraveltest.Client{f.creator, f.other, f.viewer} {
			browser.PostJSON(purchasePath(order, action), decision).AssertStatus(403).AssertJSONPath("message", "approval_forbidden")
		}
	}
	// 即使建立人本身有核准上限，也不能核准或退回自己的單。
	if _, err := db.Exec(f.client.Context(), "update users set purchase_approval_limit=100000 where id=(select created_by from purchase_orders where id=?)", order.ID); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"approval", "rejection"} {
		f.creator.PostJSON(purchasePath(order, action), decision).AssertStatus(403).AssertJSONPath("message", "self_approval")
	}
	f.client.AssertDatabaseHas("purchase_orders", db.Values{"id": order.ID, "status": "pending_approval"})
}

func TestPurchaseOrderCreateReplayAmountsAndValidation(t *testing.T) {
	f := newPurchaseFixture(t)
	input := f.input(3, 110)
	input.Urgent, input.ExpectedDate, input.Note = true, "2026-12-18", "合成備註"
	order := f.create("create-key-001", input)
	// 330 * 5% = 16.5，四捨五入為 17。
	if order.Status != "draft" || order.Revision != 1 || order.Subtotal != "330" || order.Tax != "17" || order.Total != "347" || !strings.HasPrefix(order.Number, "PO-") || order.ExpectedDate != "2026-12-18" {
		t.Fatalf("建立結果錯誤：%+v", order)
	}
	if len(order.ApprovalReasons) != 1 || order.ApprovalReasons[0] != "urgent" {
		t.Fatalf("核准原因錯誤：%v", order.ApprovalReasons)
	}
	line := order.Lines[0]
	if line.Stock != 18 || line.ReorderLevel != 40 || line.InTransit != "0" || *line.Amount != 330 || len(order.Events) != 1 {
		t.Fatalf("明細錯誤：%+v", order)
	}
	if replay := f.create("create-key-001", input); replay.ID != order.ID {
		t.Fatal("重送應回原單")
	}
	browser := f.creator.WithHeader("Idempotency-Key", "create-key-001")
	input.Note = "不同內容"
	browser.PostJSON("/api/purchase-orders", input).AssertStatus(409).AssertJSONPath("message", "idempotency_conflict")
	f.client.AssertDatabaseCount("purchase_orders", 1)

	f.creator.PostJSON("/api/purchase-orders", f.input(1, 1)).AssertStatus(422)
	invalid := []actions.PurchaseOrderInput{f.input(0, 1), f.input(1000001, 1), f.input(1, 0), f.input(1, 10000001), {SupplierID: f.supplier}, {Lines: f.input(1, 1).Lines}}
	duplicate := f.input(1, 1)
	duplicate.Lines = append(duplicate.Lines, duplicate.Lines[0])
	badDate, longNote := f.input(1, 1), f.input(1, 1)
	badDate.ExpectedDate, longNote.Note = "2026-02-30", strings.Repeat("長", 501)
	browser = f.creator.WithHeader("Idempotency-Key", strings.Repeat("x", 16))
	for _, bad := range append(invalid, duplicate, badDate, longNote) {
		browser.PostJSON("/api/purchase-orders", bad).AssertStatus(422)
	}
	missingSupplier, missingProduct := f.input(1, 1), f.input(1, 1)
	missingSupplier.SupplierID, missingProduct.Lines[0].ProductID = 999999, 999999
	browser.PostJSON("/api/purchase-orders", missingSupplier).AssertStatus(404)
	browser.PostJSON("/api/purchase-orders", missingProduct).AssertStatus(404)
	f.client.AssertDatabaseCount("purchase_orders", 1)
	f.viewer.GetJSON("/api/purchase-orders/999999").AssertStatus(404)
	for _, query := range []string{"status=x", "page=0", "limit=101", "page=abc"} {
		f.viewer.GetJSON("/api/purchase-orders?" + query).AssertStatus(422)
	}
}

func TestPurchaseOrderDraftWithoutPriceThenSubmitAndApprove(t *testing.T) {
	f := newPurchaseFixture(t)
	input := f.input(30, 1)
	input.Lines[0].UnitPrice = nil
	order := f.create("draft-key-001", input)
	if order.Total != "0" || order.Lines[0].UnitPrice != nil || order.Lines[0].Amount != nil {
		t.Fatalf("草稿應允許未填單價：%+v", order)
	}
	f.creator.PostJSON(purchasePath(order, "submission"), actions.PurchaseDecision{Revision: 1}).AssertStatus(422).AssertJSONPath("message", "unit_price_required")
	f.approver.PostJSON(purchasePath(order, "approval"), actions.PurchaseDecision{Revision: 1}).AssertStatus(409)

	update := actions.PurchaseOrderUpdate{PurchaseOrderInput: f.input(30, 1000), Revision: 1}
	order = f.creator.PutJSON(purchasePath(order, ""), update).AssertOK().JSON[purchaseResponse]().Data
	f.creator.PutJSON(purchasePath(order, ""), update).AssertStatus(409).AssertJSONPath("message", "state_conflict")
	f.creator.PostJSON(purchasePath(order, "submission"), actions.PurchaseDecision{Revision: 1}).AssertStatus(409)

	pending := f.submit(order)
	if pending.Status != "pending_approval" || pending.Revision != 3 || pending.SubmittedAt == nil || pending.Total != "31500" || pending.ApprovalReasons[0] != "over_30000" {
		t.Fatalf("送審結果錯誤：%+v", pending)
	}
	if replay := f.submit(order); replay.Revision != 3 || len(replay.Events) != 3 {
		t.Fatalf("送審重送不一致：%+v", replay)
	}
	update.Revision = 3
	f.creator.PutJSON(purchasePath(order, ""), update).AssertStatus(409)
	f.viewer.GetJSON("/api/purchase-orders?status=pending_approval").AssertOK().AssertJSONPath("counts.pending_approval", 1).AssertJSONPath("data.0.id", order.ID)

	decision := actions.PurchaseDecision{Revision: 3}
	approved := f.approver.PostJSON(purchasePath(order, "approval"), decision).AssertOK().JSON[purchaseResponse]().Data
	if approved.Status != "approved" || approved.DecidedBy == nil || approved.DecidedAt == nil {
		t.Fatalf("核准結果錯誤：%+v", approved)
	}
	f.approver.PostJSON(purchasePath(order, "approval"), decision).AssertOK()
	f.approver.PostJSON(purchasePath(order, "rejection"), actions.PurchaseDecision{Revision: 3, Reason: "other"}).AssertStatus(409)
	f.creator.PutJSON(purchasePath(order, ""), update).AssertStatus(409)
	f.client.AssertDatabaseCount("purchase_order_events", 4)
	// 核准只改採購單狀態，不動庫存、也不建立入庫單。
	f.client.AssertDatabaseCount("receipt_orders", 0)
	f.client.AssertDatabaseHas("products", db.Values{"id": f.products[0], "stock": 18})
}

// 待點收的入庫單若已收到一部分，在途只計尚未到貨的數量；超收不可變成負數，也不可抵銷其他單據。
func TestPurchaseOrderInTransitExcludesReceivedQuantity(t *testing.T) {
	f := newPurchaseFixture(t)
	ctx := f.client.Context()
	purchase := f.create("in-transit-purchase", f.input(1, 1))
	var lines []int64
	for i, expected := range []int64{10, 5} {
		order, err := actions.CreateReceiptOrder(ctx, purchase.CreatedBy, fmt.Sprintf("in-transit-receipt-%d", i), actions.OrderInput{SupplierID: f.supplier, Lines: []actions.ExpectedLine{{ProductID: f.products[0], ExpectedQuantity: expected}}})
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, order.Lines[0].ID)
	}
	check := func(want string) {
		t.Helper()
		f.viewer.GetJSON(purchasePath(purchase, "")).AssertOK().AssertJSONPath("data.lines.0.in_transit", want)
	}
	check("15")
	// 分批收貨 API 由 ERP-S043 提供，這裡直接寫入部分已收的狀態。
	for _, step := range []struct {
		received int64
		want     string
	}{{4, "11"}, {10, "5"}, {12, "5"}} {
		if _, err := db.Exec(ctx, "update receipt_order_lines set received_quantity=? where id=?", step.received, lines[0]); err != nil {
			t.Fatal(err)
		}
		check(step.want)
	}
}

func TestPurchaseOrderRejectEditResubmit(t *testing.T) {
	f := newPurchaseFixture(t)
	order := f.submit(f.create("reject-key-001", f.input(40, 165)))
	path := purchasePath(order, "rejection")
	for _, bad := range []actions.PurchaseDecision{{Revision: order.Revision}, {Revision: order.Revision, Reason: "nope"}, {Revision: order.Revision, Reason: "other", Comment: strings.Repeat("長", 501)}} {
		f.approver.PostJSON(path, bad).AssertStatus(422)
	}
	decision := actions.PurchaseDecision{Revision: order.Revision, Reason: "quantity_too_high", Comment: "請改為 20 盒"}
	rejected := f.approver.PostJSON(path, decision).AssertOK().JSON[purchaseResponse]().Data
	if rejected.Status != "rejected" || *rejected.RejectionReason != "quantity_too_high" || rejected.RejectionComment != "請改為 20 盒" {
		t.Fatalf("退回結果錯誤：%+v", rejected)
	}
	f.approver.PostJSON(path, decision).AssertOK()
	decision.Comment = "不同說明"
	f.approver.PostJSON(path, decision).AssertStatus(409)

	edited := f.creator.PutJSON(purchasePath(order, ""), actions.PurchaseOrderUpdate{PurchaseOrderInput: f.input(20, 165), Revision: rejected.Revision}).AssertOK().JSON[purchaseResponse]().Data
	again := f.submit(edited)
	if again.Status != "pending_approval" || again.RejectionReason != nil || again.DecidedBy != nil {
		t.Fatalf("重新送審結果錯誤：%+v", again)
	}
	// 舊版本的核准請求不能套用在改過的內容上。
	f.approver.PostJSON(purchasePath(order, "approval"), actions.PurchaseDecision{Revision: order.Revision}).AssertStatus(409)
	f.approver.PostJSON(purchasePath(order, "approval"), actions.PurchaseDecision{Revision: again.Revision}).AssertOK()
}

func TestPurchaseOrderApprovalLimit(t *testing.T) {
	f := newPurchaseFixture(t)
	// 95,238 加稅 4,762 為 100,000；多 1 元即超過上限。
	exact := f.submit(f.create("limit-key-001", f.input(1, 95238)))
	over := f.submit(f.create("limit-key-002", f.input(1, 95239)))
	if exact.Total != "100000" || over.Total != "100001" {
		t.Fatalf("金額錯誤：%s %s", exact.Total, over.Total)
	}
	f.approver.PostJSON(purchasePath(exact, "approval"), actions.PurchaseDecision{Revision: exact.Revision}).AssertOK()
	f.approver.PostJSON(purchasePath(over, "approval"), actions.PurchaseDecision{Revision: over.Revision}).AssertStatus(403).AssertJSONPath("message", "approval_limit_exceeded")
	f.client.AssertDatabaseHas("purchase_orders", db.Values{"id": over.ID, "status": "pending_approval"})
}
