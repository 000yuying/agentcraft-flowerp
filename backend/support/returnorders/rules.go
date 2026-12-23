package returnorders

import (
	"fmt"
	"time"

	orders "app/support/receiptorders"
)

const (
	KindSupplier = "supplier"
	KindCustomer = "customer"

	// TrialPeriodDays 為客戶退回的鑑賞期天數；超過者退款需填原因。
	TrialPeriodDays = 7
	MaxAmount       = 100_000_000
)

const (
	DispositionDeducted         = "deducted"
	DispositionDirect           = "direct"
	DispositionRestock          = "restock"
	DispositionReturnToSupplier = "return_to_supplier"
	DispositionScrap            = "scrap"
)

// Number 依單據種類與台北日期產生單號，如 RTV-20261214-0002。
func Number(kind string, now time.Time, id int64) string {
	prefix := "RTV"
	if kind == KindCustomer {
		prefix = "RMA"
	}
	return fmt.Sprintf("%s-%s-%04d", prefix, now.In(orders.Taipei).Format("20060102"), id)
}

// Disposition 回傳原因對應的庫存處理；原因不屬於該種類時 ok 為 false。
// 供應商多送尚未入帳，直接退回不動庫存；其餘退供應商要扣庫存，
// 但原進貨單點收為品項損壞者沒有入帳，由建立退貨單時改為直接退回。
// 客戶退回依檢驗結果決定去向：可再售回儲位、包裝瑕疵轉退供應商、報廢。
func Disposition(kind, reason string) (string, bool) {
	switch kind {
	case KindSupplier:
		switch reason {
		case "box_damaged", "quality_defect", "other":
			return DispositionDeducted, true
		case "oversent":
			return DispositionDirect, true
		}
	case KindCustomer:
		switch reason {
		case "resellable":
			return DispositionRestock, true
		case "packaging_defect":
			return DispositionReturnToSupplier, true
		case "scrap":
			return DispositionScrap, true
		}
	}
	return "", false
}

// DaysSince 回傳出貨日到今天（台北日期）相隔的整天數。
func DaysSince(shipped time.Time, now time.Time) int {
	today := now.In(orders.Taipei)
	a := time.Date(shipped.Year(), shipped.Month(), shipped.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}

// OverTrialPeriod 為出貨日起算超過鑑賞期天數。
func OverTrialPeriod(shipped time.Time, now time.Time) bool {
	return DaysSince(shipped, now) > TrialPeriodDays
}
