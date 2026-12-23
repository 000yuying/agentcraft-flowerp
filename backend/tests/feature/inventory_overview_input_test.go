package feature_test

import (
	"testing"

	"app/tests"
)

// 權限改以資料庫現況判斷後，查詢參數檢查需要真實帳號，不能再用只存在記憶體的使用者。
func TestInventoryOverviewHTTPInput(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/inventory-overview").AssertStatus(401)
	client.WithToken("invalid-token").GetJSON("/api/inventory-overview").AssertStatus(401)
	for _, role := range []string{"viewer", "operator"} {
		user := roleUser(t, client, role)
		browser := client.ActingAs(&user)
		for _, query := range []string{"low_stock=1", "low_stock=TRUE", "low_stock=x%27", "page=0", "page=-1", "page=1.5", "page=1000001", "page=999999999999999999999", "limit=0", "limit=101", "limit=abc"} {
			browser.GetJSON("/api/inventory-overview?" + query).AssertStatus(422)
		}
	}
}
