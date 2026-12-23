package permissions

import (
	"slices"
	"strings"
	"testing"
)

// 逐格抄錄設計稿 ERPPermissions 的預設勾選：v 檢視、e 建立／編輯、a 核准、d 刪除／作廢、x 匯出。
func TestRolesMatchDesign(t *testing.T) {
	features := []Feature{PurchaseOrders, Receipts, Shipping, Returns, Transfers, Scraps, Suppliers, AuditLogs}
	letters := map[string]Action{"v": View, "e": Edit, "a": Approve, "d": Void, "x": Export}
	for role, cells := range map[string]string{
		"manager":    "veadx veadx veadx veadx veadx veadx vedx vx",
		"purchaser":  "vex v v ve v v vex -",
		"receiver":   "v ve - ve ve ve v -",
		"picker":     "- - ve - ve ve - -",
		"shipper":    "- - ve v - ve - -",
		"accountant": "vx vx vx vx vx vx vx vx",
		"admin":      "- - - - - - - vx",
		// 既有角色不在設計稿內：入庫員可作業、檢視者唯讀，兩者都看不到操作紀錄。
		"operator": "ve ve ve ve ve ve ve -",
		"viewer":   "v v v v v v v -",
	} {
		for i, cell := range strings.Fields(cells) {
			for letter, action := range letters {
				if want := strings.Contains(cell, letter); Allows(role, features[i], action) != want {
					t.Errorf("%s 的 %s.%s 應為 %v", role, features[i], action, want)
				}
			}
		}
	}
	if len(Roles) != 9 {
		t.Fatalf("職位數量 = %d；新增職位時要同步這份對照與資料庫限制", len(Roles))
	}
}

func TestSensitivePermissionHolders(t *testing.T) {
	for _, tc := range []struct {
		feature Feature
		action  Action
		want    []string
	}{
		{PurchaseOrders, Approve, []string{"manager"}},
		{Stocktakes, Approve, []string{"manager"}},
		{Members, View, []string{"manager", "admin"}},
		{Members, Edit, []string{"manager", "admin"}},
	} {
		if got := Holders(tc.feature, tc.action); !slices.Equal(got, tc.want) {
			t.Errorf("%s.%s 的職位 = %v，應為 %v", tc.feature, tc.action, got, tc.want)
		}
	}
	for _, role := range Roles {
		if (role.PurchaseApprovalLimit != nil) != Allows(role.Key, PurchaseOrders, Approve) {
			t.Errorf("%s 的核准上限與核准權限不一致", role.Key)
		}
		// 職責分離：除了設計稿明定的倉管主任，同一職位不可同時建立與核准採購單。
		if role.Key != "manager" && Allows(role.Key, PurchaseOrders, Edit) && Allows(role.Key, PurchaseOrders, Approve) {
			t.Errorf("%s 不可同時建立與核准採購單", role.Key)
		}
	}
}

func TestUnknownIsDenied(t *testing.T) {
	for _, role := range []string{"", "root", "Manager", "manager "} {
		if Allows(role, Inventory, View) {
			t.Errorf("未知職位 %q 應拒絕", role)
		}
	}
	if Allows("manager", "unlisted", View) || Allows("manager", AuditLogs, Edit) || Allows("manager", Inventory, "unlisted") {
		t.Error("未列出的權限應拒絕")
	}
}
