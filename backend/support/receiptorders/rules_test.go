package receiptorders

import (
	"testing"
	"time"
)

func TestNumberUsesTaipeiDateAndMinimumPadding(t *testing.T) {
	now := time.Date(2026, 12, 6, 17, 0, 0, 0, time.UTC)
	if got := Number(now, 12); got != "IN-20261207-0012" {
		t.Fatal(got)
	}
	if got := Number(now, 12345); got != "IN-20261207-12345" {
		t.Fatal(got)
	}
}
func TestDaysFillsThirtyDatesAcrossYear(t *testing.T) {
	now := time.Date(2027, 1, 1, 18, 0, 0, 0, time.UTC)
	days := Days(now, map[string]string{"2027-01-02": "9007199254740993"})
	if len(days) != 30 || days[0].Date != "2026-12-04" || days[0].Quantity != "0" || days[29].Date != "2027-01-02" || days[29].Quantity != "9007199254740993" {
		t.Fatalf("日期補零不符：%+v", days)
	}
}
