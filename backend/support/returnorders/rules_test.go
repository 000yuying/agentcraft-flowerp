package returnorders

import (
	"testing"
	"time"
)

func TestNumberUsesPrefixAndTaipeiDate(t *testing.T) {
	now := time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC)
	if got := Number(KindSupplier, now, 2); got != "RTV-20261214-0002" {
		t.Fatal(got)
	}
	if got := Number(KindCustomer, now, 5); got != "RMA-20261214-0005" {
		t.Fatal(got)
	}
}

func TestDispositionByKindAndReason(t *testing.T) {
	for _, tc := range []struct {
		kind, reason, want string
		ok                 bool
	}{
		{KindSupplier, "box_damaged", DispositionDeducted, true},
		{KindSupplier, "oversent", DispositionDirect, true},
		{KindCustomer, "resellable", DispositionRestock, true},
		{KindCustomer, "packaging_defect", DispositionReturnToSupplier, true},
		{KindCustomer, "scrap", DispositionScrap, true},
		{KindSupplier, "resellable", "", false},
		{KindCustomer, "oversent", "", false},
		{"other", "scrap", "", false},
	} {
		got, ok := Disposition(tc.kind, tc.reason)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s/%s：%q %v", tc.kind, tc.reason, got, ok)
		}
	}
}

func TestOverTrialPeriodBoundary(t *testing.T) {
	now := time.Date(2026, 12, 13, 4, 0, 0, 0, time.UTC)
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	if OverTrialPeriod(day(6), now) {
		t.Fatal("第 7 天內仍在鑑賞期")
	}
	if !OverTrialPeriod(day(5), now) {
		t.Fatal("超過 7 天應標示")
	}
}
