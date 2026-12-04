package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_191407_add_active_status_to_users_table", Run: addActiveStatusToUsersTable},
	{Name: "2026_12_03_191433_create_businesses_table", Run: createBusinessesTable},
	{Name: "2026_12_03_191459_create_outlets_table", Run: createOutletsTable},
	{Name: "2026_12_03_191525_create_access_control_tables", Run: createAccessControlTables},
	{Name: "2026_12_03_191534_create_catalog_tables", Run: createCatalogTables},
	{Name: "2026_12_03_191543_create_inventory_tables", Run: createInventoryTables},
	{Name: "2026_12_03_191600_create_retail_operations_tables", Run: createRetailOperationsTables},
	{Name: "2026_12_04_100000_create_sales_returns_tables", Run: createSalesReturnsTables},
	{Name: "2026_12_04_110000_create_stock_transfers_tables", Run: createStockTransfersTables},
	{Name: "2026_12_04_120000_create_stock_opnames_tables", Run: createStockOpnamesTables},
	{Name: "2026_12_04_130000_create_pos_holds_tables", Run: createPosHoldsTables},
	{Name: "2026_12_04_140000_add_variant_label_to_products_table", Run: addVariantLabelToProductsTable},
	{Name: "2026_12_04_150000_create_expenses_table", Run: createExpensesTable},
	{Name: "2026_12_04_160000_create_promotions_tables", Run: createPromotionsTables},
	{Name: "2026_12_04_170000_create_purchase_returns", Run: createPurchaseReturns},
	{Name: "2026_12_04_180000_create_loyalty_tables", Run: createLoyaltyTables},
	{Name: "2026_12_04_190000_add_active_status_to_catalog_attributes", Run: addActiveStatusToCatalogAttributes},
	{Name: "2026_12_04_200000_add_expiry_batch_tracking", Run: addExpiryBatchTracking},
	{Name: "2026_12_04_210000_add_promotion_rules", Run: addPromotionRules},
	{Name: "2026_12_05_100000_add_image_path_to_products", Run: addImagePathToProducts},
}
