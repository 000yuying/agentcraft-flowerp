package actions

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"app/support/inventory"
	"go.laravel.com/db"
)

var ErrReceiptForbidden = errors.New("使用者沒有入庫權限")
var ErrReceiptConflict = errors.New("冪等鍵已用於不同入庫內容")
var ErrReceiptKey = errors.New("冪等鍵長度必須為 8～128 個字元")

type Receipt struct {
	ID         int64 `json:"id"`
	UserID     int64 `json:"user_id"`
	ProductID  int64 `json:"product_id"`
	Quantity   int64 `json:"quantity"`
	StockAfter int64 `json:"stock_after,string"`
}

func ReceiveStock(ctx context.Context, actor, product, quantity int64, key string) (Receipt, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if len(key) < 8 || len(key) > 128 || strings.TrimSpace(key) != key {
		return Receipt{}, ErrReceiptKey
	}
	if _, err := inventory.StockAfterReceipt(0, quantity); err != nil {
		return Receipt{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (Receipt, error) {
		user, err := db.SelectOne[struct{ Role string }](ctx, "select inventory_role as role from users where id = ?", actor)
		if err != nil {
			return Receipt{}, err
		}
		if user.Role != "operator" {
			return Receipt{}, ErrReceiptForbidden
		}
		if _, err = db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?, 0))", strings.Join([]string{"receipt", key}, ":")+":"+strconv.FormatInt(actor, 10)); err != nil {
			return Receipt{}, err
		}
		previous, err := db.Select[Receipt](ctx, "select id,user_id,product_id,quantity,stock_after from stock_receipts where user_id = ? and idempotency_key = ?", actor, key)
		if err != nil {
			return Receipt{}, err
		}
		if len(previous) > 0 {
			if previous[0].ProductID != product || previous[0].Quantity != quantity {
				return Receipt{}, ErrReceiptConflict
			}
			return previous[0], nil
		}
		item, err := db.SelectOne[struct{ Stock int64 }](ctx, "select stock from products where id = ? for update", product)
		if err != nil {
			return Receipt{}, err
		}
		stock, err := inventory.StockAfterReceipt(item.Stock, quantity)
		if err != nil {
			return Receipt{}, err
		}
		if _, err = db.Exec(ctx, "update products set stock = ?, updated_at = current_timestamp where id = ?", stock, product); err != nil {
			return Receipt{}, err
		}
		return db.SelectOne[Receipt](ctx, "insert into stock_receipts (user_id,product_id,quantity,stock_after,idempotency_key) values (?,?,?,?,?) returning id,user_id,product_id,quantity,stock_after", actor, product, quantity, stock, key)
	})
}
