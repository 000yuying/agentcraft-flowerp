package spike

import "testing"

func issue(stock, requested int) (int, bool) {
	if requested <= 0 || requested > stock {
		return stock, false
	}
	return stock - requested, true
}

func TestIssueDoesNotCreateNegativeStock(t *testing.T) {
	remaining, ok := issue(3, 2)
	if !ok || remaining != 1 {
		t.Fatal("正常出庫失敗")
	}
	remaining, ok = issue(3, 4)
	if ok || remaining != 3 {
		t.Fatal("不足庫存不應異動")
	}
	remaining, ok = issue(3, -1)
	if ok || remaining != 3 {
		t.Fatal("負數出庫不應增加庫存")
	}
}
