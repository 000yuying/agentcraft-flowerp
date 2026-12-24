package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_06_000001_create_inventory", Run: createInventory},
	{Name: "2026_12_06_000002_add_token_expiry", Run: addTokenExpiry},
	{Name: "2026_12_07_000001_create_receipt_orders", Run: createReceiptOrders},
	{Name: "2026_12_07_000002_create_api_tokens", Run: createAPITokens},
	{Name: "2026_12_21_000001_create_purchase_orders", Run: createPurchaseOrders},
	{Name: "2026_12_21_000002_add_supplier_profiles", Run: addSupplierProfiles},
	{Name: "2026_12_22_000001_create_return_orders", Run: createReturnOrders},
	{Name: "2026_12_22_000001_create_stock_scraps", Run: createStockScraps},
	{Name: "2026_12_22_000001_create_stocktakes", Run: createStocktakes},
	{Name: "2026_12_23_000039_add_roles_and_member_status", Run: addRolesAndMemberStatus},
	{Name: "2026_12_23_000043_create_receipt_batches", Run: createReceiptBatches},
	{Name: "2026_12_23_000044_drop_personal_approvers", Run: dropPersonalApprovers},
}
