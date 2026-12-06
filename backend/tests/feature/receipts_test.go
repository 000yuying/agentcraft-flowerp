package feature_test

import (
	"context"
	"errors"
	"testing"

	"app/actions"
	"app/database/factories"
	"app/support/inventory"
	"app/tests"
	"go.laravel.com/db"
)

func receiptFixture(t *testing.T) (context.Context, int64, int64) {
	t.Helper()
	client := tests.New(t)
	user := client.Create(factories.User)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "update users set inventory_role='operator' where id=?", user.ID); err != nil {
		t.Fatal(err)
	}
	product, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values ('fixture-sku','合成商品',10) returning id")
	if err != nil {
		t.Fatal(err)
	}
	return ctx, user.ID, product.ID
}
func TestReceiptPersistsOnceAndRejectsConflictingReplay(t *testing.T) {
	ctx, actor, product := receiptFixture(t)
	first, err := actions.ReceiveStock(ctx, actor, product, 5, "receipt-key-001")
	if err != nil {
		t.Fatal(err)
	}
	second, err := actions.ReceiveStock(ctx, actor, product, 5, "receipt-key-001")
	if err != nil || first != second || first.StockAfter != 15 {
		t.Fatalf("重送結果不一致：%+v %+v %v", first, second, err)
	}
	if _, err = actions.ReceiveStock(ctx, actor, product, 6, "receipt-key-001"); !errors.Is(err, actions.ErrReceiptConflict) {
		t.Fatalf("應拒絕不同內容：%v", err)
	}
	state, err := db.SelectOne[struct {
		Stock int64
		Count int64
	}](ctx, "select stock,(select count(*) from stock_receipts) as count from products where id=?", product)
	if err != nil || state.Stock != 15 || state.Count != 1 {
		t.Fatalf("庫存或入庫數量不正確：%+v %v", state, err)
	}
}
func TestReceiptRejectsViewerAndInvalidQuantity(t *testing.T) {
	ctx, actor, product := receiptFixture(t)
	if _, err := actions.ReceiveStock(ctx, actor, product, 0, "receipt-key-002"); !errors.Is(err, inventory.ErrInvalidQuantity) {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "update users set inventory_role='viewer' where id=?", actor); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ReceiveStock(ctx, actor, product, 5, "receipt-key-002"); !errors.Is(err, actions.ErrReceiptForbidden) {
		t.Fatal(err)
	}
	state, err := db.SelectOne[struct{ Stock int64 }](ctx, "select stock from products where id=?", product)
	if err != nil || state.Stock != 10 {
		t.Fatalf("拒絕後庫存應不變：%+v %v", state, err)
	}
}
func TestReceiptRollsBackStockWhenLedgerInsertFails(t *testing.T) {
	ctx, actor, product := receiptFixture(t)
	if _, err := db.Exec(ctx, "alter table stock_receipts add constraint injected_receipt_failure check(quantity<>13)"); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ReceiveStock(ctx, actor, product, 13, "receipt-key-003"); err == nil {
		t.Fatal("故障注入應使交易失敗")
	}
	state, err := db.SelectOne[struct {
		Stock int64
		Count int64
	}](ctx, "select stock,(select count(*) from stock_receipts) as count from products where id=?", product)
	if err != nil || state.Stock != 10 || state.Count != 0 {
		t.Fatalf("應完整回滾：%+v %v", state, err)
	}
}
