package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestOwnerImportsProductsFromCSVWithPriceHistory(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("product-images"))
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "csv-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis CSV"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "CSV", Name: "Toko", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.Upload("/products", url.Values{
		"name": {"Bukan Gambar"}, "sku": {"FILE-INVALID"}, "cost_price": {"1000"}, "selling_price": {"1500"},
		"minimum_stock": {"0"}, "stock_quantity": {"0"}, "stock_tracked": {"true"}, "tracks_expiry": {"false"}, "is_active": {"true"},
	}, webtest.FakeFile("image", "produk.png", 1)).AssertInvalid("image")
	invalidProducts, err := db.Table("products").WhereEq("business_id", business.ID).WhereEq("sku", "FILE-INVALID").Count(client.Context())
	if err != nil || invalidProducts != 0 {
		t.Fatalf("invalid image upload created %d products (error: %v)", invalidProducts, err)
	}
	client.Upload("/products", url.Values{
		"name": {"Produk Foto"}, "sku": {"FOTO-01"}, "cost_price": {"1000"}, "selling_price": {"1500"},
		"minimum_stock": {"0"}, "stock_quantity": {"0"}, "stock_tracked": {"true"}, "tracks_expiry": {"false"}, "is_active": {"true"},
	}, webtest.FakeImage("image", "produk.png", 32, 32)).AssertRedirect("/products")
	imageProduct, err := model.Query[models.Product]().WhereEq("business_id", business.ID).WhereEq("sku", "FOTO-01").First(client.Context())
	if err != nil || imageProduct.ImagePath == nil {
		t.Fatalf("uploaded product image was not saved: product=%+v err=%v", imageProduct, err)
	}
	client.Disk("product-images").AssertExists(*imageProduct.ImagePath)
	client.Get("/products").AssertInertia("Products/Index")
	client.Get("/pos").AssertInertia("POS/Index")
	oldImagePath := *imageProduct.ImagePath
	client.Upload("/products/"+strconv.FormatInt(imageProduct.ID, 10), url.Values{
		"_method": {"PUT"}, "name": {imageProduct.Name}, "sku": {imageProduct.SKU}, "cost_price": {"1000"}, "selling_price": {"1500"},
		"minimum_stock": {"0"}, "stock_quantity": {"0"}, "stock_tracked": {"true"}, "tracks_expiry": {"false"}, "is_active": {"true"},
	}, webtest.FakeImage("image", "produk-baru.png", 32, 32)).AssertRedirect("/products")
	imageProduct, err = model.Find[models.Product](client.Context(), imageProduct.ID)
	if err != nil || imageProduct.ImagePath == nil || *imageProduct.ImagePath == oldImagePath {
		t.Fatalf("product image was not replaced: product=%+v err=%v", imageProduct, err)
	}
	client.Disk("product-images").AssertMissing(oldImagePath)
	client.Disk("product-images").AssertExists(*imageProduct.ImagePath)
	client.PostJSON("/brands", map[string]any{"name": "Kopi Nusantara", "is_active": true}).AssertRedirect("/catalog/attributes")
	client.PostJSON("/units", map[string]any{"name": "Pieces", "abbreviation": "pcs", "is_active": true}).AssertRedirect("/catalog/attributes")
	brand, err := db.Table("brands").WhereEq("business_id", business.ID).First[models.Brand](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	unit, err := db.Table("units").WhereEq("business_id", business.ID).First[models.Unit](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/catalog/attributes").AssertInertia("CatalogAttributes/Index").AssertProp("brands.0.name", brand.Name).AssertProp("units.0.abbreviation", "PCS")
	csv := "name,sku,barcode,category_id,cost_price,selling_price,minimum_stock,stock_tracked,is_active\nTeh Melati,TEH-01,8990001,,4000,6500,3,true,true\n"
	client.PostJSON("/products/import", map[string]string{"csv": csv}).AssertRedirect("/products")

	product, err := model.Query[models.Product]().WhereEq("business_id", business.ID).WhereEq("sku", "TEH-01").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if product.Name != "Teh Melati" || product.CostPrice != 4000 || product.SellingPrice != 6500 || !product.StockTracked || !product.IsActive {
		t.Fatalf("unexpected imported product: %+v", product)
	}
	histories, err := db.Table("product_price_histories").WhereEq("product_id", product.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if histories != 2 {
		t.Fatalf("recorded %d price history rows, want 2", histories)
	}

	client.PostJSON("/products", map[string]any{
		"name": "Kopi Bubuk", "sku": "KOPI-01", "brand_id": brand.ID, "unit_id": unit.ID, "cost_price": 5000, "selling_price": 8000,
		"minimum_stock": "2", "stock_quantity": "5", "stock_tracked": true, "is_active": true,
	}).AssertRedirect("/products")
	stockProduct, err := model.Query[models.Product]().WhereEq("business_id", business.ID).WhereEq("sku", "KOPI-01").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stockProduct.BrandID == nil || *stockProduct.BrandID != brand.ID || stockProduct.UnitID == nil || *stockProduct.UnitID != unit.ID {
		t.Fatalf("product references are brand=%v unit=%v, want brand=%d unit=%d", stockProduct.BrandID, stockProduct.UnitID, brand.ID, unit.ID)
	}
	client.PutJSON(fmt.Sprintf("/brands/%d", brand.ID), map[string]any{"name": brand.Name, "is_active": false}).AssertRedirect("/catalog/attributes")
	client.PutJSON(fmt.Sprintf("/units/%d", unit.ID), map[string]any{"name": unit.Name, "abbreviation": unit.Abbreviation, "is_active": false}).AssertRedirect("/catalog/attributes")
	stock, err := db.Table("inventories").WhereEq("product_id", stockProduct.ID).WhereEq("outlet_id", outlet.ID).First[models.Inventory](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !stock.Quantity.Equal(numeric.FromInt(5)) || !stock.AverageUnitCost.Equal(numeric.FromInt(5000)) {
		t.Fatalf("initial outlet stock is %s at cost %s, want 5 at 5000", stock.Quantity.String(), stock.AverageUnitCost.String())
	}
	client.PutJSON("/products/"+strconv.FormatInt(stockProduct.ID, 10), map[string]any{
		"name": stockProduct.Name, "sku": stockProduct.SKU, "barcode": nil, "category_id": nil, "brand_id": brand.ID, "unit_id": unit.ID,
		"cost_price": 5200, "selling_price": 8500, "minimum_stock": "2", "stock_quantity": "2",
		"stock_tracked": true, "is_active": true,
	}).AssertRedirect("/products")
	client.PutJSON(fmt.Sprintf("/brands/%d", brand.ID), map[string]any{"name": brand.Name, "is_active": true}).AssertRedirect("/catalog/attributes")
	client.PutJSON(fmt.Sprintf("/units/%d", unit.ID), map[string]any{"name": unit.Name, "abbreviation": unit.Abbreviation, "is_active": true}).AssertRedirect("/catalog/attributes")
	priceHistoryCount, err := db.Table("product_price_histories").WhereEq("product_id", stockProduct.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if priceHistoryCount != 4 {
		t.Fatalf("recorded %d price history rows after price update, want 4", priceHistoryCount)
	}
	client.Get("/products/"+strconv.FormatInt(stockProduct.ID, 10)+"/prices").AssertInertia("Products/Prices").
		AssertProp("product.sku", "KOPI-01").AssertProp("history.total", 4)
	client.Get(fmt.Sprintf("/products/%d/label", stockProduct.ID)).AssertInertia("Products/Label").AssertProp("product.sku", "KOPI-01")

	foreignBusiness := models.Business{Name: "Bisnis lain"}
	if err := model.Create(client.Context(), &foreignBusiness); err != nil {
		t.Fatal(err)
	}
	foreignProduct := models.Product{BusinessID: foreignBusiness.ID, Name: "Produk privat", SKU: "PRIVATE-1", IsActive: true}
	if err := model.Create(client.Context(), &foreignProduct); err != nil {
		t.Fatal(err)
	}
	client.Get("/products/" + strconv.FormatInt(foreignProduct.ID, 10) + "/prices").AssertStatus(404)
	updatedStock, err := model.Find[models.Inventory](client.Context(), stock.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updatedStock.Quantity.Equal(numeric.FromInt(2)) {
		t.Fatalf("updated outlet stock is %s, want 2", updatedStock.Quantity.String())
	}
	movements, err := db.Table("inventory_movements").WhereEq("product_id", stockProduct.ID).WhereEq("outlet_id", outlet.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if movements != 2 {
		t.Fatalf("recorded %d stock ledger movements, want 2", movements)
	}
	client.PostJSON("/products", map[string]any{
		"name": stockProduct.Name, "sku": "KOPI-500", "barcode": "8990002", "category_id": nil,
		"parent_product_id": stockProduct.ID, "variant_label": "500g",
		"cost_price": 2500, "selling_price": 4000, "minimum_stock": "1", "stock_quantity": "3",
		"stock_tracked": true, "is_active": true,
	}).AssertRedirect("/products")
	variant, err := model.Query[models.Product]().WhereEq("business_id", business.ID).WhereEq("sku", "KOPI-500").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if variant.ParentProductID == nil || *variant.ParentProductID != stockProduct.ID || variant.VariantLabel == nil || *variant.VariantLabel != "500g" || variant.Name != stockProduct.Name {
		t.Fatalf("unexpected product variant: %+v", variant)
	}
	variantStock, err := db.Table("inventories").WhereEq("product_id", variant.ID).WhereEq("outlet_id", outlet.ID).First[models.Inventory](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !variantStock.Quantity.Equal(numeric.FromInt(3)) {
		t.Fatalf("variant stock is %s, want 3", variantStock.Quantity.String())
	}
	client.Get("/pos?q=KOPI-500").AssertInertia("POS/Index").
		AssertProp("search", "KOPI-500").
		AssertProp("products.total", 1).
		AssertProp("products.data.0.variant_label", "500g").
		AssertProp("products.data.0.name", stockProduct.Name)
	newProductName := "Kopi Nusantara"
	client.PutJSON("/products/"+strconv.FormatInt(stockProduct.ID, 10), map[string]any{
		"name": newProductName, "sku": stockProduct.SKU, "barcode": nil, "category_id": nil, "brand_id": brand.ID, "unit_id": unit.ID,
		"cost_price": 5200, "selling_price": 8500, "minimum_stock": "2", "stock_quantity": "2",
		"stock_tracked": true, "is_active": true,
	}).AssertRedirect("/products")
	variant, err = model.Find[models.Product](client.Context(), variant.ID)
	if err != nil || variant.Name != newProductName {
		t.Fatalf("variant name is %q after renaming its parent, want %q (error: %v)", variant.Name, newProductName, err)
	}
}
