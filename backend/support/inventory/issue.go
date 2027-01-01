package inventory

import "errors"

const MaxIssueQuantity = MaxReceiptQuantity

var (
	ErrInvalidIssueQuantity = errors.New("出庫數量必須為 1～1,000,000 的整數")
	ErrInsufficientStock    = errors.New("庫存不足，出庫後會變成負數")
)

// StockAfterIssue 計算扣庫存後的數量；結果小於 0 時回傳 ErrInsufficientStock，
// FlowERP 不允許任何單據讓帳上庫存變成負數（設計稿 ERP-15：系統規則，不提供強制送出）。
func StockAfterIssue(current, quantity int64) (int64, error) {
	if quantity < 1 || quantity > MaxIssueQuantity {
		return 0, ErrInvalidIssueQuantity
	}
	if current < 0 {
		return 0, ErrInvalidStock
	}
	if quantity > current {
		return 0, ErrInsufficientStock
	}
	return current - quantity, nil
}
