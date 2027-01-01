package feature_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"app/actions"
	"app/database/factories"
	"app/support/inventory"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

type issueFixture struct {
	client                   *laraveltest.Client
	ctx                      context.Context
	filter, cup, nuts, empty int64
}

// 對應設計稿 ERP-15 的出貨確認範例：帳上 60／3／22，另有一個帳上為零的品項。
func newIssueFixture(t *testing.T) issueFixture {
	t.Helper()
	client := tests.New(t)
	ctx := client.Context()
	f := issueFixture{client: client, ctx: ctx}
	for _, p := range []struct {
		target       *int64
		sku          string
		stock, level int64
	}{{&f.filter, "issue-drp", 60, 20}, {&f.cup, "issue-cup", 3, 2}, {&f.nuts, "issue-nut", 22, 20}, {&f.empty, "issue-empty", 0, 0}} {
		row, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock,reorder_level) values (?,'出庫合成商品',?,?) returning id", p.sku, p.stock, p.level)
		if err != nil {
			t.Fatal(err)
		}
		*p.target = row.ID
	}
	return f
}

func (f issueFixture) stocks(t *testing.T) []int64 {
	t.Helper()
	var out []int64
	for _, id := range []int64{f.filter, f.cup, f.nuts, f.empty} {
		row, err := db.SelectOne[struct{ Stock int64 }](f.ctx, "select stock from products where id=?", id)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, row.Stock)
	}
	return out
}

func TestIssueStockBlocksWholeDocumentWhenAnyLineGoesNegative(t *testing.T) {
	f := newIssueFixture(t)
	input := actions.IssueInput{Lines: []actions.IssueLine{{ProductID: f.filter, Quantity: 2}, {ProductID: f.cup, Quantity: 5}, {ProductID: f.nuts, Quantity: 2}}}
	_, err := actions.IssueStock(f.ctx, input)
	var short *actions.InsufficientStockError
	if !errors.As(err, &short) || !errors.Is(err, inventory.ErrInsufficientStock) {
		t.Fatalf("應擋下庫存不足：%v", err)
	}
	if len(short.Lines) != 1 || short.Lines[0].ProductID != f.cup || short.Lines[0].Available != 3 || short.Lines[0].Requested != 5 || short.Lines[0].After != -2 {
		t.Fatalf("不足品項不正確：%+v", short.Lines)
	}
	if got := f.stocks(t); fmt.Sprint(got) != "[60 3 22 0]" {
		t.Fatalf("擋下時不得扣任何品項：%v", got)
	}
	if _, err := actions.IssueStock(f.ctx, actions.IssueInput{Lines: []actions.IssueLine{{ProductID: f.empty, Quantity: 1}}}); !errors.Is(err, inventory.ErrInsufficientStock) {
		t.Fatalf("帳上為零不得出庫：%v", err)
	}
}

func TestIssueStockDeductsExactlyToZeroAndFlagsLowStock(t *testing.T) {
	f := newIssueFixture(t)
	checks, err := actions.IssueStock(f.ctx, actions.IssueInput{Lines: []actions.IssueLine{{ProductID: f.cup, Quantity: 3}, {ProductID: f.filter, Quantity: 2}, {ProductID: f.nuts, Quantity: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		id, after int64
		status    string
	}{{f.cup, 0, actions.IssueLowStock}, {f.filter, 58, actions.IssueOK}, {f.nuts, 20, actions.IssueLowStock}}
	for i, c := range checks {
		if c.ProductID != want[i].id || c.After != want[i].after || c.Status != want[i].status {
			t.Fatalf("第 %d 列結果不正確：%+v", i, c)
		}
	}
	if got := f.stocks(t); fmt.Sprint(got) != "[58 0 20 0]" {
		t.Fatalf("扣庫存結果不正確：%v", got)
	}
}

func TestIssueStockRejectsInvalidInputWithoutChanges(t *testing.T) {
	f := newIssueFixture(t)
	many := actions.IssueInput{}
	for i := 0; i <= actions.MaxIssueLines; i++ {
		many.Lines = append(many.Lines, actions.IssueLine{ProductID: int64(i + 1), Quantity: 1})
	}
	for name, tc := range map[string]struct {
		input actions.IssueInput
		err   error
	}{
		"沒有品項":    {actions.IssueInput{}, actions.ErrIssueInput},
		"品項過多":    {many, actions.ErrIssueInput},
		"重複品項":    {actions.IssueInput{Lines: []actions.IssueLine{{ProductID: f.filter, Quantity: 1}, {ProductID: f.filter, Quantity: 1}}}, actions.ErrIssueInput},
		"數量為零":    {actions.IssueInput{Lines: []actions.IssueLine{{ProductID: f.filter, Quantity: 0}}}, actions.ErrIssueInput},
		"數量為負":    {actions.IssueInput{Lines: []actions.IssueLine{{ProductID: f.filter, Quantity: -3}}}, actions.ErrIssueInput},
		"數量超過上限":  {actions.IssueInput{Lines: []actions.IssueLine{{ProductID: f.filter, Quantity: inventory.MaxIssueQuantity + 1}}}, actions.ErrIssueInput},
		"商品編號不合法": {actions.IssueInput{Lines: []actions.IssueLine{{ProductID: 0, Quantity: 1}}}, actions.ErrIssueInput},
		"商品不存在":   {actions.IssueInput{Lines: []actions.IssueLine{{ProductID: f.filter, Quantity: 1}, {ProductID: f.empty + 1000, Quantity: 1}}}, actions.ErrIssueNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := actions.IssueStock(f.ctx, tc.input); !errors.Is(err, tc.err) {
				t.Fatalf("預期 %v，實際 %v", tc.err, err)
			}
		})
	}
	if got := f.stocks(t); fmt.Sprint(got) != "[60 3 22 0]" {
		t.Fatalf("輸入錯誤時不得扣庫存：%v", got)
	}
}

func TestDatabaseRejectsNegativeStockAsLastDefense(t *testing.T) {
	f := newIssueFixture(t)
	err := db.Transaction(f.ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update products set stock=stock-4 where id=?", f.cup)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "check") {
		t.Fatalf("資料庫 CHECK 應擋下負庫存：%v", err)
	}
	if got := f.stocks(t); got[1] != 3 {
		t.Fatalf("資料庫擋下後庫存不得改變：%v", got)
	}
}

func TestStockCheckAPI(t *testing.T) {
	f := newIssueFixture(t)
	body := map[string]any{"lines": []map[string]any{{"product_id": f.filter, "quantity": 2}, {"product_id": f.cup, "quantity": 5}, {"product_id": f.nuts, "quantity": 2}}}
	f.client.PostJSON("/api/stock-checks", body).AssertStatus(401)
	viewer := f.client.Create(factories.User)
	browser := f.client.ActingAs(&viewer)
	browser.PostJSON("/api/stock-checks", body).AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("data.allowed", false).
		AssertJSONCount("data.lines", 3).
		AssertJSONPath("data.lines.0.status", "ok").
		AssertJSONPath("data.lines.0.after", "58").
		AssertJSONPath("data.lines.1.sku", "issue-cup").
		AssertJSONPath("data.lines.1.available", "3").
		AssertJSONPath("data.lines.1.requested", "5").
		AssertJSONPath("data.lines.1.after", "-2").
		AssertJSONPath("data.lines.1.status", "insufficient").
		AssertJSONPath("data.lines.2.status", "low_stock")
	browser.PostJSON("/api/stock-checks", map[string]any{"lines": []map[string]any{{"product_id": f.filter, "quantity": 60}}}).AssertOK().
		AssertJSONPath("data.allowed", true).
		AssertJSONPath("data.lines.0.after", "0").
		AssertJSONPath("data.lines.0.status", "low_stock")
	for name, invalid := range map[string]any{
		"沒有品項": map[string]any{"lines": []any{}},
		"重複品項": map[string]any{"lines": []map[string]any{{"product_id": f.cup, "quantity": 1}, {"product_id": f.cup, "quantity": 1}}},
		"數量為零": map[string]any{"lines": []map[string]any{{"product_id": f.cup, "quantity": 0}}},
		"數量過大": map[string]any{"lines": []map[string]any{{"product_id": f.cup, "quantity": inventory.MaxIssueQuantity + 1}}},
	} {
		t.Run(name, func(t *testing.T) {
			browser.PostJSON("/api/stock-checks", invalid).AssertStatus(422).AssertJSONPath("message", "invalid_stock_check")
		})
	}
	browser.PostJSON("/api/stock-checks", map[string]any{"lines": []map[string]any{{"product_id": f.empty + 1000, "quantity": 1}}}).AssertStatus(404).AssertJSONPath("message", "product_not_found")
	if got := f.stocks(t); fmt.Sprint(got) != "[60 3 22 0]" {
		t.Fatalf("預覽不得扣庫存：%v", got)
	}
}
