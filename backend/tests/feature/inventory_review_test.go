package feature_test

import (
	"errors"
	"fmt"
	"testing"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/db"
)

// 同一項商品分批點收、品況不同時，只有入帳的那幾批可以扣庫存；最後一批的品況不代表整行。
func TestReturnAfterMixedConditionBatchesDeductsOnlyStockedQuantity(t *testing.T) {
	for name, tc := range map[string]struct {
		conditions []string
	}{
		"先良品後損壞": {[]string{"good", "item_damaged"}},
		"先損壞後良品": {[]string{"item_damaged", "good"}},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, actor, supplier, products, location := orderFixture(t)
			order, err := actions.CreateReceiptOrder(ctx, actor, "mixed-batches-01", expectedInput(supplier, products[:1]))
			if err != nil {
				t.Fatal(err)
			}
			line := order.Lines[0].ID
			quantities := map[string]int64{"good": 3, "item_damaged": 2}
			for i, condition := range tc.conditions {
				if _, err = actions.ReceiveBatch(ctx, actor, order.ID, fmt.Sprintf("mixed-batch-00%d", i), batchInput(received(line, quantities[condition], location, condition))); err != nil {
					t.Fatal(err)
				}
			}
			if got := stockOf(t, ctx, products[0]); got != 13 {
				t.Fatalf("點收後只有良品入帳，應為 13，實際 %d", got)
			}
			f := returnFixtureData{ctx: ctx, actor: actor, supplier: supplier, products: products, location: location, receipt: order}
			give := func(key string, quantity, delta, stock int64, disposition string) {
				t.Helper()
				r, err := actions.CreateReturnOrder(ctx, actor, key, supplierReturn(f, actions.ReturnLineInput{ProductID: products[0], Quantity: quantity, Reason: "quality_defect"}))
				if err != nil {
					t.Fatal(err)
				}
				if l := r.Lines[0]; l.StockDelta != delta || l.StockAfter != stock || l.Disposition != disposition || stockOf(t, ctx, products[0]) != stock {
					t.Fatalf("退回結果錯誤：%+v", l)
				}
			}
			give("mixed-return-01", 1, 0, 13, "direct")
			give("mixed-return-02", 2, -1, 12, "deducted")
			give("mixed-return-03", 2, -2, 10, "deducted")
			if _, err := actions.CreateReturnOrder(ctx, actor, "mixed-return-04", supplierReturn(f, actions.ReturnLineInput{ProductID: products[0], Quantity: 1, Reason: "other"})); !errors.Is(err, actions.ErrReturnExceedsOriginal) {
				t.Fatalf("退滿後應擋下：%v", err)
			}
		})
	}
}

// 外箱破損的貨有入帳，用這個原因退回時要先扣有入帳的件數。
func TestBoxDamagedReturnUsesStockedQuantityFirst(t *testing.T) {
	ctx, actor, supplier, products, location := orderFixture(t)
	order, err := actions.CreateReceiptOrder(ctx, actor, "box-batches-001", expectedInput(supplier, products[:1]))
	if err != nil {
		t.Fatal(err)
	}
	line := order.Lines[0].ID
	for i, b := range []actions.ReceivedLine{received(line, 3, location, "box_damaged"), received(line, 2, location, "item_damaged")} {
		if _, err = actions.ReceiveBatch(ctx, actor, order.ID, fmt.Sprintf("box-batch-00%d", i), batchInput(b)); err != nil {
			t.Fatal(err)
		}
	}
	f := returnFixtureData{ctx: ctx, actor: actor, supplier: supplier, products: products, location: location, receipt: order}
	for i, tc := range []struct {
		quantity, stock int64
		reason          string
	}{{2, 11, "box_damaged"}, {2, 10, "box_damaged"}, {1, 10, "quality_defect"}} {
		if _, err = actions.CreateReturnOrder(ctx, actor, fmt.Sprintf("box-return-00%d", i), supplierReturn(f, actions.ReturnLineInput{ProductID: products[0], Quantity: tc.quantity, Reason: tc.reason})); err != nil {
			t.Fatal(err)
		}
		if got := stockOf(t, ctx, products[0]); got != tc.stock {
			t.Fatalf("第 %d 次退回後庫存應為 %d，實際 %d", i+1, tc.stock, got)
		}
	}
}

// 點數後、送出前進貨，不可把進貨量蓋掉；只需重盤有變動的品項。
func TestStocktakeRecountsLinesChangedAfterCounting(t *testing.T) {
	e := stocktakeFixture(t)
	s := e.countAll(t, e.create(t, "count-key-100"), []*int64{quantity(10), quantity(20), nil})
	if _, err := actions.ReceiveStock(e.ctx, e.counter.ID, e.products[0], 5, "receipt-after-count"); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.SubmitStocktake(e.ctx, e.counter.ID, s.ID); !errors.Is(err, actions.ErrStocktakeStockChanged) {
		t.Fatalf("點數後庫存變動應先重盤：%v", err)
	}
	s, err := actions.FindStocktake(e.ctx, s.ID)
	if err != nil || !s.Lines[0].NeedsRecount || s.Lines[1].NeedsRecount || s.Lines[2].NeedsRecount || s.Lines[0].SystemQuantity != nil {
		t.Fatalf("應只標出有變動的品項，且不透露數量：%+v %v", s.Lines, err)
	}
	if _, err = actions.RecordCount(e.ctx, e.counter.ID, s.ID, s.Lines[0].ID, actions.CountInput{CountedQuantity: quantity(14)}); err != nil {
		t.Fatal(err)
	}
	if s, err = actions.SubmitStocktake(e.ctx, e.counter.ID, s.ID); err != nil || *s.Lines[0].Difference != -1 {
		t.Fatalf("重盤後應可送出：%+v %v", s, err)
	}
	if _, err = actions.ApproveStocktake(e.ctx, e.reviewer.ID, s.ID, actions.ReviewInput{}); err != nil {
		t.Fatal(err)
	}
	if got := e.stocks(t)[0]; got != 14 {
		t.Fatalf("庫存應為重盤數量 14，實際 %d", got)
	}
}

// 主管填過任何一項數量，就算由別人送出，也不能覆核。
func TestStocktakeCounterCannotReviewWhenSomeoneElseSubmits(t *testing.T) {
	e := stocktakeFixture(t)
	s := e.countAll(t, e.create(t, "count-key-110"), []*int64{quantity(1), quantity(20), quantity(30)})
	if _, err := actions.RecordCount(e.ctx, e.reviewer.ID, s.ID, s.Lines[0].ID, actions.CountInput{CountedQuantity: quantity(2)}); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.SubmitStocktake(e.ctx, e.counter.ID, s.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ApproveStocktake(e.ctx, e.reviewer.ID, s.ID, actions.ReviewInput{}); !errors.Is(err, actions.ErrStocktakeSelfReview) {
		t.Fatalf("填過數量的人不能覆核：%v", err)
	}
	if got := e.stocks(t)[0]; got != 10 {
		t.Fatalf("擋下時不得調整庫存：%d", got)
	}
}

// 日期篩選以臺北日期為準：臺北 12/25 00:30 在 UTC 仍是 12/24。
func TestDateFiltersUseTaipeiDays(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	for _, query := range []string{
		fmt.Sprintf("update users set inventory_role='manager' where id=%d", user.ID),
		"insert into suppliers(id,code,name) values (900,'taipei','臺北日期')",
		"insert into products(id,sku,name,stock) values (900,'taipei','臺北日期',5)",
		fmt.Sprintf("insert into stock_scraps(user_id,product_id,quantity,reason,note,stock_after,idempotency_key,created_at) values (%d,900,1,'dropped','',4,'taipei-scrap','2026-12-24T16:30:00Z')", user.ID),
		fmt.Sprintf("insert into return_orders(number,kind,user_id,supplier_id,idempotency_key,request_hash,created_at) values ('RTV-TPE','supplier',%d,900,'taipei-return','%064d','2026-12-24T16:30:00Z')", user.ID, 0),
	} {
		if _, err := db.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	created, err := actions.CreateReceiptOrder(ctx, user.ID, "taipei-receipt", expectedInput(900, []int64{900}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, "update receipt_orders set created_at='2026-12-24T16:30:00Z' where id=?", created.ID); err != nil {
		t.Fatal(err)
	}
	var reader models.User = user
	browser := client.ActingAs(&reader)
	for _, path := range []string{"/api/scraps", "/api/return-orders", "/api/receipt-orders"} {
		browser.GetJSON(path+"?date_from=2026-12-25&date_to=2026-12-25").AssertOK().AssertJSONPath("pagination.total", 1)
		browser.GetJSON(path+"?date_from=2026-12-24&date_to=2026-12-24").AssertOK().AssertJSONPath("pagination.total", 0)
	}
}
