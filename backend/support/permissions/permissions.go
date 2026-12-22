// Package permissions 是職位與權限的唯一定義；內容對照設計稿 ERPPermissions。
// 未知職位、未列出的權限一律拒絕。
package permissions

import (
	"slices"
	"strings"
)

type Feature string

type Action string

const (
	PurchaseOrders Feature = "purchase_orders"
	Receipts       Feature = "receipts"
	Shipping       Feature = "shipping"
	Returns        Feature = "returns"
	Transfers      Feature = "transfers"
	Scraps         Feature = "scraps"
	Suppliers      Feature = "suppliers"
	AuditLogs      Feature = "audit_logs"

	// 以下四項不在設計稿的權限表內，是既有 API、盤點覆核與本功能需要的補充。
	Inventory  Feature = "inventory"
	Dashboard  Feature = "dashboard"
	Stocktakes Feature = "stocktakes"
	Members    Feature = "members"
)

const (
	View    Action = "view"
	Edit    Action = "edit"
	Approve Action = "approve"
	Void    Action = "void"
	Export  Action = "export"
)

// Role 的 grants 依功能列出允許的動作；沒有列出的功能與動作就是沒有權限。
type Role struct {
	Key  string
	Name string
	Note string
	// PurchaseApprovalLimit 是採購核准上限（新臺幣元）；nil 代表不能核准。
	PurchaseApprovalLimit *int64
	grants                map[Feature][]Action
}

var full = []Action{View, Edit, Approve, Void, Export}

var Roles = []Role{
	{Key: "manager", Name: "倉管主任", Note: "全倉管理、核准", PurchaseApprovalLimit: new(int64(100_000)), grants: map[Feature][]Action{
		PurchaseOrders: full, Receipts: full, Shipping: full, Returns: full, Transfers: full, Scraps: full,
		Suppliers: {View, Edit, Void, Export}, AuditLogs: {View, Export},
		Inventory: {View}, Dashboard: {View}, Stocktakes: {View, Edit, Approve}, Members: {View, Edit},
	}},
	{Key: "purchaser", Name: "採購", Note: "建立採購單、供應商", grants: map[Feature][]Action{
		PurchaseOrders: {View, Edit, Export}, Receipts: {View}, Shipping: {View}, Returns: {View, Edit},
		Transfers: {View}, Scraps: {View}, Suppliers: {View, Edit, Export}, Inventory: {View},
	}},
	{Key: "receiver", Name: "收貨員", Note: "點收入庫、退貨收回", grants: map[Feature][]Action{
		PurchaseOrders: {View}, Receipts: {View, Edit}, Returns: {View, Edit}, Transfers: {View, Edit},
		Scraps: {View, Edit}, Suppliers: {View}, Inventory: {View},
	}},
	{Key: "picker", Name: "揀貨員", Note: "揀貨、補貨", grants: map[Feature][]Action{
		Shipping: {View, Edit}, Transfers: {View, Edit}, Scraps: {View, Edit}, Inventory: {View},
	}},
	{Key: "shipper", Name: "出貨員", Note: "包裝、物流單號、交寄", grants: map[Feature][]Action{
		Shipping: {View, Edit}, Returns: {View}, Scraps: {View, Edit},
	}},
	{Key: "accountant", Name: "會計", Note: "唯讀＋匯出", grants: map[Feature][]Action{
		PurchaseOrders: {View, Export}, Receipts: {View, Export}, Shipping: {View, Export}, Returns: {View, Export},
		Transfers: {View, Export}, Scraps: {View, Export}, Suppliers: {View, Export}, AuditLogs: {View, Export},
		Inventory: {View}, Dashboard: {View},
	}},
	{Key: "admin", Name: "系統管理員", Note: "帳號與裝置", grants: map[Feature][]Action{
		AuditLogs: {View, Export}, Members: {View, Edit},
	}},
	// 既有兩種角色原樣保留，升級後權限不增不減；不核准、不作廢、不匯出。
	{Key: "operator", Name: "入庫員", Note: "既有角色：日常作業", grants: map[Feature][]Action{
		PurchaseOrders: {View, Edit}, Receipts: {View, Edit}, Shipping: {View, Edit}, Returns: {View, Edit},
		Transfers: {View, Edit}, Scraps: {View, Edit}, Suppliers: {View, Edit}, Stocktakes: {View, Edit},
		Inventory: {View}, Dashboard: {View},
	}},
	{Key: "viewer", Name: "檢視者", Note: "既有角色：唯讀", grants: map[Feature][]Action{
		PurchaseOrders: {View}, Receipts: {View}, Shipping: {View}, Returns: {View}, Transfers: {View},
		Scraps: {View}, Suppliers: {View}, Stocktakes: {View}, Inventory: {View}, Dashboard: {View},
	}},
}

func Find(key string) (Role, bool) {
	index := slices.IndexFunc(Roles, func(role Role) bool { return role.Key == key })
	if index < 0 {
		return Role{}, false
	}
	return Roles[index], true
}

func Allows(role string, feature Feature, action Action) bool {
	found, ok := Find(role)
	return ok && slices.Contains(found.grants[feature], action)
}

// Permissions 以「功能.動作」列出職位的權限，依字母排序。
func (r Role) Permissions() []string {
	names := []string{}
	for feature, actions := range r.grants {
		for _, action := range actions {
			names = append(names, string(feature)+"."+string(action))
		}
	}
	slices.Sort(names)
	return names
}

func Keys() []string {
	keys := make([]string, len(Roles))
	for i, role := range Roles {
		keys[i] = role.Key
	}
	return keys
}

// Holders 回傳擁有指定權限的職位代碼。
func Holders(feature Feature, action Action) []string {
	keys := []string{}
	for _, role := range Roles {
		if Allows(role.Key, feature, action) {
			keys = append(keys, role.Key)
		}
	}
	return keys
}

// Describe 列出「代碼 名稱」，供指令提示使用。
func Describe() string {
	items := make([]string, len(Roles))
	for i, role := range Roles {
		items[i] = role.Key + " " + role.Name
	}
	return strings.Join(items, "／")
}
