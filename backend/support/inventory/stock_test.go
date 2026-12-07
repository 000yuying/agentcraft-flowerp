package inventory

import (
	"errors"
	"math"
	"testing"
)

func TestStockAfterReceipt(t *testing.T) {
	cases := []struct {
		name                    string
		current, quantity, want int64
		err                     error
	}{
		{"正常入庫", 10, 5, 15, nil},
		{"最大單次數量", 0, 1_000_000, 1_000_000, nil},
		{"零數量", 10, 0, 0, ErrInvalidQuantity},
		{"負數", 10, -1, 0, ErrInvalidQuantity},
		{"超過單次上限", 10, 1_000_001, 0, ErrInvalidQuantity},
		{"無效既有庫存", -1, 1, 0, ErrInvalidStock},
		{"庫存溢位", math.MaxInt64, 1, 0, ErrStockOverflow},
		{"恰好達到儲存上限", math.MaxInt64 - 1, 1, math.MaxInt64, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := StockAfterReceipt(c.current, c.quantity)
			if got != c.want || !errors.Is(err, c.err) {
				t.Fatalf("庫存=%d，錯誤=%v；預期 %d／%v", got, err, c.want, c.err)
			}
		})
	}
}
