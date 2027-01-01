// Package scraps 放破損報廢的業務常數。原因清單與數量上限屬產品決定（見 docs/ai/ERP-S047.md），集中一處方便調整。
package scraps

const MaxQuantity int64 = 1_000_000
const MaxNoteRunes = 500

// Reasons 對應設計稿「破損報廢」的六種原因；尚待本人確認，目前不寫入資料庫約束。
var Reasons = []string{"expired", "dropped", "box_damaged", "package_leak", "quality_defect", "customer_return"}

func ValidReason(reason string) bool {
	for _, r := range Reasons {
		if r == reason {
			return true
		}
	}
	return false
}
