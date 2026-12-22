package inventory

import (
	"errors"
	"testing"
)

func TestStockAfterIssue(t *testing.T) {
	for _, tc := range []struct {
		name              string
		current, quantity int64
		after             int64
		err               error
	}{
		{"剛好扣完", 5, 5, 0, nil},
		{"一般扣庫存", 60, 2, 58, nil},
		{"超過帳上庫存", 3, 5, 0, ErrInsufficientStock},
		{"帳上為零", 0, 1, 0, ErrInsufficientStock},
		{"數量為零", 10, 0, 0, ErrInvalidIssueQuantity},
		{"數量為負", 10, -1, 0, ErrInvalidIssueQuantity},
		{"數量超過上限", 2_000_000, MaxIssueQuantity + 1, 0, ErrInvalidIssueQuantity},
		{"既有庫存不合法", -1, 1, 0, ErrInvalidStock},
	} {
		t.Run(tc.name, func(t *testing.T) {
			after, err := StockAfterIssue(tc.current, tc.quantity)
			if !errors.Is(err, tc.err) || after != tc.after {
				t.Fatalf("結果 %d %v，預期 %d %v", after, err, tc.after, tc.err)
			}
		})
	}
}
