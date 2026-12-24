package feature_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

type stocktakeEnv struct {
	ctx      context.Context
	client   *laraveltest.Client
	counter  models.User
	reviewer models.User
	location int64
	products []int64
}

// stocktakeFixture 建立盤點員、覆核人（另一個 operator，並列入 stocktake_reviewers）、一個儲位與三項庫存 10、20、30 的商品。
func stocktakeFixture(t *testing.T) stocktakeEnv {
	t.Helper()
	client := tests.New(t)
	ctx := client.Context()
	env := stocktakeEnv{ctx: ctx, client: client, counter: client.Create(factories.User), reviewer: client.Create(factories.User)}
	for _, query := range []string{
		fmt.Sprintf("update users set inventory_role='operator' where id in (%d,%d)", env.counter.ID, env.reviewer.ID),
		fmt.Sprintf("insert into stocktake_reviewers(user_id) values (%d)", env.reviewer.ID),
	} {
		if _, err := db.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	location, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into storage_locations(code,zone) values ('A3-01','測試貨架') returning id")
	if err != nil {
		t.Fatal(err)
	}
	env.location = location.ID
	for i := 1; i <= 3; i++ {
		p, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values (?,?,?) returning id", fmt.Sprintf("count-%d", i), "合成盤點品項", i*10)
		if err != nil {
			t.Fatal(err)
		}
		env.products = append(env.products, p.ID)
	}
	return env
}

func (e stocktakeEnv) create(t *testing.T, key string) actions.Stocktake {
	t.Helper()
	s, err := actions.CreateStocktake(e.ctx, e.counter.ID, key, actions.StocktakeInput{LocationID: e.location, Note: "合成盤點", ProductIDs: e.products})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func quantity(v int64) *int64 { return &v }

// countAll 依序填入實盤數量；nil 代表「找不到這項」。
func (e stocktakeEnv) countAll(t *testing.T, s actions.Stocktake, counts []*int64) actions.Stocktake {
	t.Helper()
	var err error
	for i, line := range s.Lines {
		input := actions.CountInput{CountedQuantity: counts[i], Missing: counts[i] == nil}
		if s, err = actions.RecordCount(e.ctx, e.counter.ID, s.ID, line.ID, input); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func (e stocktakeEnv) stocks(t *testing.T) []int64 {
	t.Helper()
	rows, err := db.Select[struct{ Stock int64 }](e.ctx, "select stock from products where id = any(?::bigint[]) order by id", e.products)
	if err != nil {
		t.Fatal(err)
	}
	out := []int64{}
	for _, r := range rows {
		out = append(out, r.Stock)
	}
	return out
}

func TestStocktakeCreateReplayConflictAndValidation(t *testing.T) {
	e := stocktakeFixture(t)
	first := e.create(t, "count-key-001")
	if first.Status != "counting" || first.LineCount != 3 || first.CountedCount != 0 || first.DifferenceCount != nil || len(first.Lines) != 3 {
		t.Fatalf("建立結果錯誤：%+v", first)
	}
	replay := e.create(t, "count-key-001")
	if !reflect.DeepEqual(first, replay) {
		t.Fatal("重送結果不一致")
	}
	if _, err := actions.CreateStocktake(e.ctx, e.counter.ID, "count-key-001", actions.StocktakeInput{LocationID: e.location, ProductIDs: e.products}); !errors.Is(err, actions.ErrStocktakeConflict) {
		t.Fatalf("同鍵不同內容應衝突：%v", err)
	}
	for name, input := range map[string]actions.StocktakeInput{
		"沒有品項":  {LocationID: e.location},
		"重複品項":  {LocationID: e.location, ProductIDs: []int64{e.products[0], e.products[0]}},
		"沒有儲位":  {ProductIDs: e.products},
		"品項過多":  {LocationID: e.location, ProductIDs: make([]int64, actions.MaxStocktakeLines+1)},
		"品項編號錯": {LocationID: e.location, ProductIDs: []int64{0}},
	} {
		if _, err := actions.CreateStocktake(e.ctx, e.counter.ID, "count-key-bad", input); !errors.Is(err, actions.ErrStocktakeInput) {
			t.Fatalf("%s 應回輸入錯誤：%v", name, err)
		}
	}
	if _, err := actions.CreateStocktake(e.ctx, e.counter.ID, "count-key-404", actions.StocktakeInput{LocationID: e.location, ProductIDs: []int64{e.products[0], 999999}}); !errors.Is(err, actions.ErrStocktakeNotFound) {
		t.Fatalf("不存在的品項應回 404：%v", err)
	}
	if _, err := actions.CreateStocktake(e.ctx, e.counter.ID, "short", actions.StocktakeInput{LocationID: e.location, ProductIDs: e.products}); !errors.Is(err, actions.ErrReceiptKey) {
		t.Fatalf("冪等鍵過短應拒絕：%v", err)
	}
	viewer := e.client.Create(factories.User)
	if _, err := actions.CreateStocktake(e.ctx, viewer.ID, "count-key-002", actions.StocktakeInput{LocationID: e.location, ProductIDs: e.products}); !errors.Is(err, actions.ErrStocktakeForbidden) {
		t.Fatalf("檢視者不能建立：%v", err)
	}
}

func TestStocktakeBlindCountSubmitAndApproveAdjustsStock(t *testing.T) {
	e := stocktakeFixture(t)
	s := e.create(t, "count-key-010")
	line := s.Lines[0].ID
	for _, input := range []actions.CountInput{{}, {CountedQuantity: quantity(1), Missing: true}, {CountedQuantity: quantity(-1)}, {CountedQuantity: quantity(1_000_001)}} {
		if _, err := actions.RecordCount(e.ctx, e.counter.ID, s.ID, line, input); !errors.Is(err, actions.ErrStocktakeInput) {
			t.Fatalf("不合法數量應拒絕 %+v：%v", input, err)
		}
	}
	if _, err := actions.RecordCount(e.ctx, e.counter.ID, s.ID, 999999, actions.CountInput{CountedQuantity: quantity(1)}); !errors.Is(err, actions.ErrStocktakeNotFound) {
		t.Fatalf("不屬於此單的明細應回 404：%v", err)
	}
	s, err := actions.RecordCount(e.ctx, e.counter.ID, s.ID, line, actions.CountInput{CountedQuantity: quantity(3)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := actions.SubmitStocktake(e.ctx, e.counter.ID, s.ID); !errors.Is(err, actions.ErrStocktakeIncomplete) {
		t.Fatalf("未盤完不能送出：%v", err)
	}
	s = e.countAll(t, s, []*int64{quantity(8), quantity(20), nil})
	for _, l := range s.Lines {
		if l.SystemQuantity != nil || l.Difference != nil {
			t.Fatalf("盤點中不得透露系統數量：%+v", l)
		}
	}
	if s.CountedCount != 3 || s.DifferenceCount != nil {
		t.Fatalf("盤點進度錯誤：%+v", s)
	}
	submitted, err := actions.SubmitStocktake(e.ctx, e.counter.ID, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if submitted.Status != "submitted" || *submitted.DifferenceCount != 2 || *submitted.Lines[0].SystemQuantity != 10 || *submitted.Lines[0].Difference != -2 || *submitted.Lines[1].Difference != 0 || !submitted.Lines[2].Missing || submitted.Lines[2].Difference != nil {
		t.Fatalf("送出後差異錯誤：%+v", submitted)
	}
	if replay, err := actions.SubmitStocktake(e.ctx, e.counter.ID, s.ID); err != nil || !reflect.DeepEqual(replay, submitted) {
		t.Fatalf("送出重送不一致：%v", err)
	}
	if _, err := actions.RecordCount(e.ctx, e.counter.ID, s.ID, line, actions.CountInput{CountedQuantity: quantity(9)}); !errors.Is(err, actions.ErrStocktakeState) {
		t.Fatalf("送出後不能改數量：%v", err)
	}
	if got := e.stocks(t); !reflect.DeepEqual(got, []int64{10, 20, 30}) {
		t.Fatalf("覆核前不得調整庫存：%v", got)
	}
	if _, err := actions.ApproveStocktake(e.ctx, e.counter.ID, s.ID, actions.ReviewInput{}); !errors.Is(err, actions.ErrStocktakeForbidden) {
		t.Fatalf("沒有覆核權限應拒絕：%v", err)
	}
	approved, err := actions.ApproveStocktake(e.ctx, e.reviewer.ID, s.ID, actions.ReviewInput{Comment: "差異已確認"})
	if err != nil {
		t.Fatal(err)
	}
	if approved.Status != "approved" || *approved.ReviewedBy != e.reviewer.ID || *approved.Lines[0].StockAfter != 8 || *approved.Lines[1].StockAfter != 20 || approved.Lines[2].StockAfter != nil {
		t.Fatalf("覆核結果錯誤：%+v", approved)
	}
	if got := e.stocks(t); !reflect.DeepEqual(got, []int64{8, 20, 30}) {
		t.Fatalf("覆核後庫存錯誤（找不到的品項不調整）：%v", got)
	}
	ledger, err := db.Select[struct{ Quantity, StockBefore, StockAfter int64 }](e.ctx, "select quantity,stock_before,stock_after from stock_adjustments order by id")
	if err != nil || len(ledger) != 1 || ledger[0].Quantity != -2 || ledger[0].StockBefore != 10 || ledger[0].StockAfter != 8 {
		t.Fatalf("調整流水錯誤：%+v %v", ledger, err)
	}
	if replay, err := actions.ApproveStocktake(e.ctx, e.reviewer.ID, s.ID, actions.ReviewInput{}); err != nil || !reflect.DeepEqual(replay, approved) {
		t.Fatalf("覆核重送不一致：%v", err)
	}
	if _, err := actions.RejectStocktake(e.ctx, e.reviewer.ID, s.ID, actions.ReviewInput{}); !errors.Is(err, actions.ErrStocktakeState) {
		t.Fatalf("已核准不能退回：%v", err)
	}
	if got := e.stocks(t); !reflect.DeepEqual(got, []int64{8, 20, 30}) {
		t.Fatalf("重送不得重複調整：%v", got)
	}
}

func TestStocktakeReviewGuards(t *testing.T) {
	e := stocktakeFixture(t)
	if _, err := db.Exec(e.ctx, "insert into stocktake_reviewers(user_id) values (?)", e.counter.ID); err != nil {
		t.Fatal(err)
	}
	s := e.countAll(t, e.create(t, "count-key-020"), []*int64{quantity(11), quantity(20), quantity(30)})
	if _, err := actions.ApproveStocktake(e.ctx, e.reviewer.ID, s.ID, actions.ReviewInput{}); !errors.Is(err, actions.ErrStocktakeState) {
		t.Fatalf("未送出不能覆核：%v", err)
	}
	if _, err := actions.SubmitStocktake(e.ctx, e.counter.ID, s.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ApproveStocktake(e.ctx, e.counter.ID, s.ID, actions.ReviewInput{}); !errors.Is(err, actions.ErrStocktakeSelfReview) {
		t.Fatalf("送出人不能覆核自己的單：%v", err)
	}
	if _, err := actions.ReceiveStock(e.ctx, e.counter.ID, e.products[0], 5, "receipt-during-count"); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ApproveStocktake(e.ctx, e.reviewer.ID, s.ID, actions.ReviewInput{}); !errors.Is(err, actions.ErrStocktakeStockChanged) {
		t.Fatalf("送出後庫存變動應擋下：%v", err)
	}
	if got := e.stocks(t); !reflect.DeepEqual(got, []int64{15, 20, 30}) {
		t.Fatalf("擋下時不得部分調整：%v", got)
	}
	rejected, err := actions.RejectStocktake(e.ctx, e.reviewer.ID, s.ID, actions.ReviewInput{Comment: "請重盤"})
	if err != nil || rejected.Status != "rejected" || rejected.ReviewComment != "請重盤" {
		t.Fatalf("退回失敗：%+v %v", rejected, err)
	}
	if _, err := actions.ApproveStocktake(e.ctx, e.reviewer.ID, s.ID, actions.ReviewInput{}); !errors.Is(err, actions.ErrStocktakeState) {
		t.Fatalf("已退回不能核准：%v", err)
	}
	if _, err := actions.SubmitStocktake(e.ctx, e.counter.ID, s.ID); !errors.Is(err, actions.ErrStocktakeState) {
		t.Fatalf("已退回不能再送出：%v", err)
	}
	if got := e.stocks(t); !reflect.DeepEqual(got, []int64{15, 20, 30}) {
		t.Fatalf("退回不得調整庫存：%v", got)
	}
}

func TestStocktakeApprovalFailureRollsBack(t *testing.T) {
	e := stocktakeFixture(t)
	s := e.countAll(t, e.create(t, "count-key-030"), []*int64{quantity(1), quantity(2), quantity(3)})
	if _, err := actions.SubmitStocktake(e.ctx, e.counter.ID, s.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(e.ctx, fmt.Sprintf("alter table stock_adjustments add constraint injected_count_failure check(product_id<>%d)", e.products[2])); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ApproveStocktake(e.ctx, e.reviewer.ID, s.ID, actions.ReviewInput{}); err == nil {
		t.Fatal("預期調整流水寫入失敗")
	}
	if got := e.stocks(t); !reflect.DeepEqual(got, []int64{10, 20, 30}) {
		t.Fatalf("未完整回滾：%v", got)
	}
	state, err := db.SelectOne[struct{ Status string }](e.ctx, "select status from stocktakes where id=?", s.ID)
	if err != nil || state.Status != "submitted" {
		t.Fatalf("失敗後應維持待覆核：%+v %v", state, err)
	}
}

func TestStocktakeAPI(t *testing.T) {
	e := stocktakeFixture(t)
	for _, path := range []string{"/api/stocktakes", "/api/stocktakes/1"} {
		e.client.GetJSON(path).AssertStatus(401)
	}
	for _, path := range []string{"/api/stocktakes", "/api/stocktakes/1/submission", "/api/stocktakes/1/approval", "/api/stocktakes/1/rejection"} {
		e.client.PostJSON(path, map[string]any{}).AssertStatus(401)
	}
	e.client.PutJSON("/api/stocktakes/1/lines/1", map[string]any{}).AssertStatus(401)

	counter := e.client.ActingAs(&e.counter).WithHeader("Idempotency-Key", "count-api-001")
	counter.PostJSON("/api/stocktakes", map[string]any{"location_id": e.location, "product_ids": []int64{}}).AssertStatus(422).AssertJSONPath("message", "invalid_stocktake")
	created := counter.PostJSON("/api/stocktakes", map[string]any{"location_id": e.location, "note": "API 盤點", "product_ids": e.products}).AssertOK().
		AssertJSONPath("data.status", "counting").AssertJSONPath("data.location_code", "A3-01").AssertJSONPath("data.difference_count", nil).
		AssertJSONPath("data.lines.0.system_quantity", nil).AssertJSONPath("data.lines.0.counted_quantity", nil).
		JSON[struct {
		Data struct {
			ID    int64 `json:"id"`
			Lines []struct {
				ID int64 `json:"id"`
			} `json:"lines"`
		} `json:"data"`
	}]()
	id := created.Data.ID
	base := fmt.Sprintf("/api/stocktakes/%d", id)
	counter.PutJSON(fmt.Sprintf("%s/lines/%d", base, created.Data.Lines[0].ID), map[string]any{"counted_quantity": 12}).AssertOK().AssertJSONPath("data.lines.0.counted_quantity", "12").AssertJSONPath("data.counted_count", 1)
	counter.PutJSON(fmt.Sprintf("%s/lines/%d", base, created.Data.Lines[1].ID), map[string]any{"missing": true}).AssertOK().AssertJSONPath("data.lines.1.missing", true)
	counter.PutJSON(fmt.Sprintf("%s/lines/%d", base, created.Data.Lines[1].ID), map[string]any{"counted_quantity": 1, "missing": true}).AssertStatus(422)
	counter.PostJSON(base+"/submission", map[string]any{}).AssertStatus(422).AssertJSONPath("message", "stocktake_incomplete")
	counter.PutJSON(fmt.Sprintf("%s/lines/%d", base, created.Data.Lines[2].ID), map[string]any{"counted_quantity": 30}).AssertOK()
	counter.PostJSON(base+"/submission", map[string]any{}).AssertOK().AssertJSONPath("data.status", "submitted").
		AssertJSONPath("data.difference_count", 2).AssertJSONPath("data.lines.0.system_quantity", "10").AssertJSONPath("data.lines.0.difference", "2")
	counter.PostJSON(base+"/approval", map[string]any{}).AssertStatus(403).AssertJSONPath("message", "stocktake_forbidden")

	viewer := e.client.Create(factories.User)
	browser := e.client.ActingAs(&viewer)
	browser.GetJSON("/api/stocktakes?status=submitted").AssertOK().AssertJSONPath("counts.submitted", 1).AssertJSONPath("pagination.total", 1).AssertJSONPath("data.0.id", id)
	browser.GetJSON("/api/stocktakes?status=draft").AssertStatus(422)
	browser.GetJSON("/api/stocktakes?limit=0").AssertStatus(422)
	browser.GetJSON("/api/stocktakes/999999").AssertStatus(404).AssertJSONPath("message", "stocktake_not_found")
	browser.WithHeader("Idempotency-Key", "count-api-002").PostJSON("/api/stocktakes", map[string]any{"location_id": e.location, "product_ids": e.products}).AssertStatus(403)
	browser.PutJSON(fmt.Sprintf("%s/lines/%d", base, created.Data.Lines[0].ID), map[string]any{"counted_quantity": 1}).AssertStatus(403)

	reviewer := e.client.ActingAs(&e.reviewer)
	reviewer.PostJSON(base+"/approval", map[string]any{"comment": "確認"}).AssertOK().AssertJSONPath("data.status", "approved").AssertJSONPath("data.lines.0.stock_after", "12")
	reviewer.PostJSON(base+"/rejection", map[string]any{}).AssertStatus(409).AssertJSONPath("message", "stocktake_state")
	browser.GetJSON(base).AssertOK().AssertJSONPath("data.review_comment", "確認")
}

func TestDemoResetClearsStocktakes(t *testing.T) {
	t.Setenv("FLOWERP_DEMO_PASSWORD", rand.Text())
	client := tests.New(t, laraveltest.Env(map[string]string{"DATABASE_URL": demoDatabaseURL(t), "FLOWERP_DEMO_MODE": "true"}))
	visitor := client.Create(factories.User)
	ctx := client.Context()
	for _, query := range []string{
		"insert into storage_locations(code,zone) values ('VISITOR-LOC','訪客儲位')",
		"insert into products(sku,name,stock) values ('VISITOR-COUNT','訪客盤點商品',3)",
		fmt.Sprintf("insert into stocktake_reviewers(user_id) values (%d)", visitor.ID),
		fmt.Sprintf("insert into stocktakes(number,location_id,created_by,idempotency_key) select 'VISITOR-CNT',id,%d,'visitor-count-key' from storage_locations where code='VISITOR-LOC'", visitor.ID),
		"insert into stocktake_lines(stocktake_id,product_id,counted_quantity,system_quantity) select s.id,p.id,2,3 from stocktakes s,products p where p.sku='VISITOR-COUNT'",
		fmt.Sprintf("insert into stock_adjustments(stocktake_line_id,product_id,user_id,quantity,stock_before,stock_after) select id,product_id,%d,-1,3,2 from stocktake_lines", visitor.ID),
	} {
		if _, err := db.Exec(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	client.Command("inventory:demo-reset").AssertSuccessful()
	for _, table := range []string{"stocktakes", "stocktake_lines", "stock_adjustments", "stocktake_reviewers"} {
		client.AssertDatabaseCount(table, 0)
	}
	client.AssertDatabaseMissing("users", db.Values{"email": visitor.Email})
}
