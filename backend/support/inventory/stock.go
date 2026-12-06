package inventory

import (
	"errors"
	"math"
)

const MaxReceiptQuantity int64 = 1_000_000

var (
	ErrInvalidQuantity = errors.New("入庫數量必須為 1～1,000,000 的整數")
	ErrInvalidStock    = errors.New("既有庫存不可為負數")
	ErrStockOverflow   = errors.New("庫存已超過可儲存上限")
)

func StockAfterReceipt(current, quantity int64) (int64, error) {
	if quantity < 1 || quantity > MaxReceiptQuantity {
		return 0, ErrInvalidQuantity
	}
	if current < 0 {
		return 0, ErrInvalidStock
	}
	if current > math.MaxInt64-quantity {
		return 0, ErrStockOverflow
	}
	return current + quantity, nil
}
