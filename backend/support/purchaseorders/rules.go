package purchaseorders

import (
	"fmt"
	"slices"
	"time"

	"app/support/receiptorders"
)

const (
	// ApprovalThreshold 是設計稿 ERP-04 的主任核准門檻（含稅總計「超過」才算）。
	ApprovalThreshold = 30000
	MaxLines          = 50
	MaxUnitPrice      = 10000000
)

var RejectionReasons = []string{"quantity_too_high", "price_abnormal", "change_supplier", "delivery_too_late", "other"}

func ValidRejectionReason(reason string) bool { return slices.Contains(RejectionReasons, reason) }

func ApprovalReasons(total int64, urgent bool) []string {
	reasons := []string{}
	if total > ApprovalThreshold {
		reasons = append(reasons, "over_30000")
	}
	if urgent {
		reasons = append(reasons, "urgent")
	}
	return reasons
}

func Number(now time.Time, id int64) string {
	return fmt.Sprintf("PO-%s-%04d", now.In(receiptorders.Taipei).Format("20060102"), id)
}
