package products

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ProductForm struct {
	Name            string          `json:"name"`
	SKU             string          `json:"sku"`
	Barcode         *string         `json:"barcode"`
	Image           *web.Upload     `json:"image"`
	CategoryID      *int64          `json:"category_id"`
	BrandID         *int64          `json:"brand_id"`
	UnitID          *int64          `json:"unit_id"`
	ParentProductID *int64          `json:"parent_product_id"`
	VariantLabel    string          `json:"variant_label"`
	CostPrice       int64           `json:"cost_price"`
	SellingPrice    int64           `json:"selling_price"`
	MinimumStock    numeric.Decimal `json:"minimum_stock"`
	StockQuantity   numeric.Decimal `json:"stock_quantity"`
	StockTracked    bool            `json:"stock_tracked"`
	TracksExpiry    bool            `json:"tracks_expiry"`
	IsActive        bool            `json:"is_active"`
}

func (f *ProductForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SKU, rule.Required, rule.Max(80)),
		rule.Field(&f.Image, rule.Image, rule.Max(5120)),
		rule.Field(&f.CostPrice, rule.Min(0)),
		rule.Field(&f.SellingPrice, rule.Min(0)),
		rule.Field(&f.MinimumStock, rule.Numeric, rule.Min(0)),
		rule.Field(&f.StockQuantity, rule.Numeric, rule.Min(0)),
	)
}

type Search struct {
	Q string `json:"q"`
}

type PriceHistoryRow struct {
	ID        int64     `json:"id"`
	UserName  *string   `json:"user_name"`
	PriceType string    `json:"price_type"`
	OldPrice  *int64    `json:"old_price"`
	NewPrice  int64     `json:"new_price"`
	ChangedAt time.Time `json:"changed_at"`
}

type ParentOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ProductListItem struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	SKU             string          `json:"sku"`
	Barcode         *string         `json:"barcode"`
	ImageURL        *string         `json:"image_url"`
	CategoryID      *int64          `json:"category_id"`
	BrandID         *int64          `json:"brand_id"`
	UnitID          *int64          `json:"unit_id"`
	ParentProductID *int64          `json:"parent_product_id"`
	VariantLabel    *string         `json:"variant_label"`
	CostPrice       int64           `json:"cost_price"`
	SellingPrice    int64           `json:"selling_price"`
	MinimumStock    numeric.Decimal `json:"minimum_stock"`
	StockTracked    bool            `json:"stock_tracked"`
	TracksExpiry    bool            `json:"tracks_expiry"`
	IsActive        bool            `json:"is_active"`
}

type ImportForm struct {
	CSV string `json:"csv"`
}

func (f *ImportForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CSV, rule.Required))
}

type csvProduct struct {
	name, sku, barcode, category string
	cost, selling                int64
	minimum                      numeric.Decimal
	stockTracked, active         bool
	tracksExpiry                 bool
}

type importValidationError struct{ message string }

func (e importValidationError) Error() string { return e.message }

type productUpdateError struct{ field, message string }

func (e productUpdateError) Error() string { return e.message }

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "products.view")
	if denied != nil {
		return denied
	}
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	query := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereNull("deleted_at")
	term := strings.TrimSpace(search.Q)
	if term != "" {
		query = query.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("name", "%"+term+"%", false).
				OrWhereLike("sku", "%"+term+"%", false).
				OrWhereLike("barcode", "%"+term+"%", false).
				OrWhereLike("variant_label", "%"+term+"%", false)
		})
	}
	page, err := query.OrderByDesc("id").Paginate[models.Product](r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	productRows := make([]ProductListItem, 0, len(page.Items()))
	for _, product := range page.Items() {
		var imageURL *string
		if product.ImagePath != nil {
			url, err := storage.Use("product-images").URL(r, *product.ImagePath)
			if err != nil {
				return web.Fail(err)
			}
			imageURL = &url
		}
		productRows = append(productRows, ProductListItem{
			ID: product.ID, Name: product.Name, SKU: product.SKU, Barcode: product.Barcode, ImageURL: imageURL,
			CategoryID: product.CategoryID, BrandID: product.BrandID, UnitID: product.UnitID,
			ParentProductID: product.ParentProductID, VariantLabel: product.VariantLabel, CostPrice: product.CostPrice,
			SellingPrice: product.SellingPrice, MinimumStock: product.MinimumStock, StockTracked: product.StockTracked,
			TracksExpiry: product.TracksExpiry, IsActive: product.IsActive,
		})
	}
	categories, err := db.Table("categories").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).OrderBy("name").Get[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}
	brands, err := db.Table("brands").WhereEq("business_id", outlet.BusinessID).OrderBy("name").Get[models.Brand](r)
	if err != nil {
		return web.Fail(err)
	}
	units, err := db.Table("units").WhereEq("business_id", outlet.BusinessID).OrderBy("name").Get[models.Unit](r)
	if err != nil {
		return web.Fail(err)
	}
	variantParents, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).
		WhereNull("deleted_at").WhereNull("parent_product_id").OrderBy("name").Select("id", "name").Get[ParentOption](r)
	if err != nil {
		return web.Fail(err)
	}
	stocks, err := db.Table("inventories").WhereEq("outlet_id", outlet.ID).Get[models.Inventory](r)
	if err != nil {
		return web.Fail(err)
	}
	stockByProduct := make(map[int64]string, len(stocks))
	for _, stock := range stocks {
		stockByProduct[stock.ProductID] = stock.Quantity.String()
	}

	return inertia.Render("Products/Index", inertia.Props{
		"products":       map[string]any{"data": productRows, "links": page.Links(), "total": page.Total()},
		"categories":     categories,
		"brands":         brands,
		"units":          units,
		"variantParents": variantParents,
		"stockByProduct": stockByProduct,
		"search":         term,
		"canManage":      hasPermission(r, user.ID, outlet.ID, "products.manage"),
	})
}

func Prices(r *web.Request) *web.Response {
	_, outlet, denied := authorize(r, "products.view")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("product")
	if err != nil || id < 1 {
		return web.Abort(404)
	}
	product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).WhereNull("deleted_at").Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	history, err := db.Table("product_price_histories as pph").LeftJoin("users as u", "u.id", "=", "pph.user_id").
		WhereEq("pph.product_id", product.ID).
		Select("pph.id as id", "u.name as user_name", "pph.price_type as price_type", "pph.old_price as old_price", "pph.new_price as new_price", "pph.changed_at as changed_at").
		OrderByDesc("pph.changed_at").OrderByDesc("pph.id").Paginate[PriceHistoryRow](r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Products/Prices", inertia.Props{"product": product, "history": history})
}

func Label(r *web.Request) *web.Response {
	_, outlet, denied := authorize(r, "products.view")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("product")
	if err != nil || id < 1 {
		return web.Abort(404)
	}
	product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).WhereNull("deleted_at").Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	return inertia.Render("Products/Label", inertia.Props{"product": product})
}

func Export(r *web.Request) *web.Response {
	_, outlet, denied := authorize(r, "products.view")
	if denied != nil {
		return denied
	}
	products, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereNull("deleted_at").OrderBy("name").Get[models.Product](r)
	if err != nil {
		return web.Fail(err)
	}
	var output strings.Builder
	writer := csv.NewWriter(&output)
	if err := writer.Write([]string{"name", "sku", "barcode", "category_id", "cost_price", "selling_price", "minimum_stock", "stock_tracked", "tracks_expiry", "is_active"}); err != nil {
		return web.Fail(err)
	}
	for _, product := range products {
		categoryID := ""
		if product.CategoryID != nil {
			categoryID = strconv.FormatInt(*product.CategoryID, 10)
		}
		barcode := ""
		if product.Barcode != nil {
			barcode = *product.Barcode
		}
		if err := writer.Write([]string{product.Name, product.SKU, barcode, categoryID, strconv.FormatInt(product.CostPrice, 10),
			strconv.FormatInt(product.SellingPrice, 10), product.MinimumStock.String(), strconv.FormatBool(product.StockTracked), strconv.FormatBool(product.TracksExpiry), strconv.FormatBool(product.IsActive)}); err != nil {
			return web.Fail(err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return web.Fail(err)
	}
	return web.Attachment("produk.csv", strings.NewReader(output.String()))
}

func Import(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "products.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[ImportForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.CSV) == 0 || len(form.CSV) > 1_000_000 {
		return web.Invalid("csv", "Isi CSV wajib ada dan maksimal berukuran 1 MB.")
	}
	reader := csv.NewReader(strings.NewReader(form.CSV))
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	headerText := strings.Join(header, ",")
	if err != nil || (headerText != "name,sku,barcode,category_id,cost_price,selling_price,minimum_stock,stock_tracked,is_active" &&
		headerText != "name,sku,barcode,category_id,cost_price,selling_price,minimum_stock,stock_tracked,tracks_expiry,is_active") {
		return web.Invalid("csv", "Gunakan kolom ekspor produk; kolom tracks_expiry bersifat opsional untuk file lama.")
	}
	reader.FieldsPerRecord = len(header)
	rows := make([]csvProduct, 0, 32)
	seenSKU := make(map[string]bool)
	seenBarcode := make(map[string]bool)
	for line := 2; ; line++ {
		record, readErr := reader.Read()
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return web.Invalid("csv", fmt.Sprintf("CSV baris %d tidak valid: %s", line, readErr))
		}
		if len(rows) >= 500 {
			return web.Invalid("csv", "Maksimal 500 produk dalam satu kali import.")
		}
		row, parseErr := parseCSVProduct(record)
		if parseErr != nil {
			return web.Invalid("csv", fmt.Sprintf("CSV baris %d: %s", line, parseErr))
		}
		if seenSKU[row.sku] || (row.barcode != "" && seenBarcode[row.barcode]) {
			return web.Invalid("csv", fmt.Sprintf("SKU atau barcode duplikat di dalam file (baris %d).", line))
		}
		seenSKU[row.sku] = true
		if row.barcode != "" {
			seenBarcode[row.barcode] = true
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return web.Invalid("csv", "CSV tidak memiliki baris produk.")
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		for _, row := range rows {
			if exists, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("sku", row.sku).Exists(ctx); err != nil {
				return err
			} else if exists {
				return importValidationError{"SKU " + row.sku + " sudah digunakan."}
			}
			if row.barcode != "" {
				if exists, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("barcode", row.barcode).Exists(ctx); err != nil {
					return err
				} else if exists {
					return importValidationError{"Barcode " + row.barcode + " sudah digunakan."}
				}
			}
			var categoryID *int64
			if row.category != "" {
				id, err := strconv.ParseInt(row.category, 10, 64)
				if err != nil {
					return importValidationError{"category_id harus berupa ID kategori yang aktif."}
				}
				if exists, err := db.Table("categories").WhereEq("business_id", outlet.BusinessID).WhereEq("id", id).WhereEq("is_active", true).Exists(ctx); err != nil {
					return err
				} else if !exists {
					return importValidationError{"Kategori " + row.category + " tidak tersedia untuk bisnis ini."}
				}
				categoryID = &id
			}
			barcode := row.barcode
			if row.tracksExpiry && !row.stockTracked {
				return importValidationError{"Produk yang melacak kedaluwarsa juga harus melacak stok."}
			}
			product := models.Product{BusinessID: outlet.BusinessID, CategoryID: categoryID, Name: row.name, SKU: row.sku,
				CostPrice: row.cost, SellingPrice: row.selling, MinimumStock: row.minimum, StockTracked: row.stockTracked,
				TracksExpiry: row.tracksExpiry, IsActive: row.active}
			if barcode != "" {
				product.Barcode = &barcode
			}
			if err := model.Create(ctx, &product); err != nil {
				return err
			}
			for _, history := range []models.ProductPriceHistory{
				{ProductID: product.ID, UserID: &user.ID, PriceType: "selling", NewPrice: product.SellingPrice},
				{ProductID: product.ID, UserID: &user.ID, PriceType: "cost", NewPrice: product.CostPrice},
			} {
				if err := model.Create(ctx, &history); err != nil {
					return err
				}
			}
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "products.imported", Details: map[string]any{"count": len(rows)}}
		return model.Create(ctx, &log)
	}); err != nil {
		if validationError, ok := err.(importValidationError); ok {
			return web.Invalid("csv", validationError.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/products")
}

func parseCSVProduct(record []string) (csvProduct, error) {
	if len(record) != 9 && len(record) != 10 {
		return csvProduct{}, fmt.Errorf("dibutuhkan 9 kolom")
	}
	row := csvProduct{name: strings.TrimSpace(record[0]), sku: strings.ToUpper(strings.TrimSpace(record[1])),
		barcode: strings.TrimSpace(record[2]), category: strings.TrimSpace(record[3])}
	if row.name == "" || len(row.name) > 255 || row.sku == "" || len(row.sku) > 80 {
		return csvProduct{}, fmt.Errorf("nama dan SKU wajib diisi; nama maksimal 255 dan SKU maksimal 80 karakter")
	}
	var err error
	if row.cost, err = strconv.ParseInt(strings.TrimSpace(record[4]), 10, 64); err != nil || row.cost < 0 {
		return csvProduct{}, fmt.Errorf("cost_price harus bilangan bulat nol atau lebih")
	}
	if row.selling, err = strconv.ParseInt(strings.TrimSpace(record[5]), 10, 64); err != nil || row.selling < 0 {
		return csvProduct{}, fmt.Errorf("selling_price harus bilangan bulat nol atau lebih")
	}
	if row.minimum, err = numeric.Parse(strings.TrimSpace(record[6])); err != nil || row.minimum.Sign() < 0 || row.minimum.Scale() > 3 {
		return csvProduct{}, fmt.Errorf("minimum_stock harus nol atau lebih dengan maksimal 3 desimal")
	}
	if row.stockTracked, err = strconv.ParseBool(strings.TrimSpace(record[7])); err != nil {
		return csvProduct{}, fmt.Errorf("stock_tracked harus true atau false")
	}
	activeColumn := 8
	if len(record) == 10 {
		if row.tracksExpiry, err = strconv.ParseBool(strings.TrimSpace(record[8])); err != nil {
			return csvProduct{}, fmt.Errorf("tracks_expiry harus true atau false")
		}
		activeColumn = 9
	}
	if row.active, err = strconv.ParseBool(strings.TrimSpace(record[activeColumn])); err != nil {
		return csvProduct{}, fmt.Errorf("is_active harus true atau false")
	}
	return row, nil
}

func Store(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "products.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	form.SKU = strings.ToUpper(strings.TrimSpace(form.SKU))
	form.VariantLabel = strings.TrimSpace(form.VariantLabel)
	if form.StockQuantity.Sign() < 0 || form.StockQuantity.Scale() > 3 {
		return web.Invalid("stock_quantity", "Stok outlet harus nol atau lebih dengan maksimal 3 angka desimal.")
	}
	if !form.StockTracked && form.StockQuantity.Sign() > 0 {
		return web.Invalid("stock_quantity", "Stok awal hanya dapat diisi jika pelacakan stok aktif.")
	}
	if form.TracksExpiry && !form.StockTracked {
		return web.Invalid("tracks_expiry", "Pelacakan batch kedaluwarsa memerlukan pelacakan stok.")
	}
	if form.TracksExpiry && form.StockQuantity.Sign() > 0 {
		return web.Invalid("stock_quantity", "Produk dengan batch kedaluwarsa harus menerima stok melalui penerimaan barang atau pergerakan stok agar tanggal lot tercatat.")
	}
	if invalid := validateReferences(r, outlet.BusinessID, &form, 0, nil); invalid != nil {
		return invalid
	}
	exists, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("sku", form.SKU).WhereNull("deleted_at").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.InvalidErrors(fieldError("sku", "SKU sudah digunakan."))
	}
	if form.Barcode != nil {
		barcode := strings.TrimSpace(*form.Barcode)
		form.Barcode = &barcode
		if barcode != "" {
			used, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("barcode", barcode).WhereNull("deleted_at").Exists(r)
			if err != nil {
				return web.Fail(err)
			}
			if used {
				return web.InvalidErrors(fieldError("barcode", "Barcode sudah digunakan."))
			}
		}
	}

	product := models.Product{
		BusinessID: outlet.BusinessID, CategoryID: form.CategoryID, BrandID: form.BrandID, UnitID: form.UnitID, ParentProductID: form.ParentProductID,
		VariantLabel: optionalString(form.VariantLabel), Name: form.Name, SKU: form.SKU,
		Barcode: form.Barcode, CostPrice: form.CostPrice, SellingPrice: form.SellingPrice,
		MinimumStock: form.MinimumStock, StockTracked: form.StockTracked, TracksExpiry: form.TracksExpiry, IsActive: form.IsActive,
	}
	if form.Image != nil {
		path, err := form.Image.Store(r, storage.Use("product-images"), "products")
		if err != nil {
			return web.Fail(err)
		}
		product.ImagePath = &path
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &product); err != nil {
			return err
		}
		priceHistory := models.ProductPriceHistory{ProductID: product.ID, UserID: &user.ID, PriceType: "selling", NewPrice: product.SellingPrice}
		if err := model.Create(ctx, &priceHistory); err != nil {
			return err
		}
		costHistory := models.ProductPriceHistory{ProductID: product.ID, UserID: &user.ID, PriceType: "cost", NewPrice: product.CostPrice}
		if err := model.Create(ctx, &costHistory); err != nil {
			return err
		}
		return setOutletStock(ctx, &product, outlet.ID, user.ID, form.StockQuantity, "Stok awal produk")
	}); err != nil {
		if product.ImagePath != nil {
			_ = storage.Use("product-images").Delete(r, *product.ImagePath)
		}
		return web.Fail(err)
	}
	return web.Redirect("/products")
}

func Update(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "products.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("product")
	if err != nil || id < 1 {
		return web.Abort(404)
	}
	product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).WhereNull("deleted_at").Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	form.SKU = strings.ToUpper(strings.TrimSpace(form.SKU))
	form.VariantLabel = strings.TrimSpace(form.VariantLabel)
	if form.StockQuantity.Sign() < 0 || form.StockQuantity.Scale() > 3 {
		return web.Invalid("stock_quantity", "Stok outlet harus nol atau lebih dengan maksimal 3 angka desimal.")
	}
	if !form.StockTracked && form.StockQuantity.Sign() > 0 {
		return web.Invalid("stock_quantity", "Kosongkan stok outlet sebelum menonaktifkan pelacakan stok.")
	}
	if form.TracksExpiry && !form.StockTracked {
		return web.Invalid("tracks_expiry", "Pelacakan batch kedaluwarsa memerlukan pelacakan stok.")
	}
	if invalid := validateReferences(r, outlet.BusinessID, &form, product.ID, &product); invalid != nil {
		return invalid
	}
	duplicate, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("sku", form.SKU).Where("id", "!=", product.ID).WhereNull("deleted_at").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if duplicate {
		return web.InvalidErrors(fieldError("sku", "SKU sudah digunakan."))
	}
	if form.Barcode != nil && strings.TrimSpace(*form.Barcode) != "" {
		duplicate, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("barcode", strings.TrimSpace(*form.Barcode)).Where("id", "!=", product.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if duplicate {
			return web.InvalidErrors(fieldError("barcode", "Barcode sudah digunakan."))
		}
		barcode := strings.TrimSpace(*form.Barcode)
		form.Barcode = &barcode
	}
	var newImagePath *string
	if form.Image != nil {
		path, err := form.Image.Store(r, storage.Use("product-images"), "products")
		if err != nil {
			return web.Fail(err)
		}
		newImagePath = &path
	}
	var oldName string
	var oldPrice, oldCost int64
	var oldImagePath *string
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		lockedProduct, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).LockForUpdate().Find(ctx, product.ID)
		if err != nil {
			return err
		}
		if err := validateExpiryTrackingChange(ctx, lockedProduct, form.TracksExpiry); err != nil {
			return err
		}
		oldImagePath = lockedProduct.ImagePath
		if form.TracksExpiry {
			stock, err := db.Table("inventories").WhereEq("product_id", lockedProduct.ID).WhereEq("outlet_id", outlet.ID).LockForUpdate().First[models.Inventory](ctx)
			if err != nil && !db.IsNotFound(err) {
				return err
			}
			if (db.IsNotFound(err) && form.StockQuantity.Sign() > 0) || (err == nil && !stock.Quantity.Equal(form.StockQuantity)) {
				return productUpdateError{"stock_quantity", "Perubahan stok produk dengan batch kedaluwarsa harus dicatat melalui pergerakan stok agar lot tetap akurat."}
			}
		}
		oldName, oldPrice, oldCost = lockedProduct.Name, lockedProduct.SellingPrice, lockedProduct.CostPrice
		lockedProduct.Name, lockedProduct.SKU, lockedProduct.Barcode = form.Name, form.SKU, form.Barcode
		lockedProduct.ParentProductID, lockedProduct.VariantLabel = form.ParentProductID, optionalString(form.VariantLabel)
		lockedProduct.CategoryID, lockedProduct.BrandID, lockedProduct.UnitID = form.CategoryID, form.BrandID, form.UnitID
		lockedProduct.CostPrice, lockedProduct.SellingPrice = form.CostPrice, form.SellingPrice
		if newImagePath != nil {
			lockedProduct.ImagePath = newImagePath
		}
		lockedProduct.MinimumStock, lockedProduct.StockTracked, lockedProduct.TracksExpiry, lockedProduct.IsActive = form.MinimumStock, form.StockTracked, form.TracksExpiry, form.IsActive
		if err := model.Save(ctx, &lockedProduct); err != nil {
			return err
		}
		if oldName != lockedProduct.Name && lockedProduct.ParentProductID == nil {
			variants, err := db.Table("products").WhereEq("parent_product_id", lockedProduct.ID).WhereNull("deleted_at").LockForUpdate().Get[models.Product](ctx)
			if err != nil {
				return err
			}
			for _, variant := range variants {
				variant.Name = lockedProduct.Name
				if err := model.Save(ctx, &variant); err != nil {
					return err
				}
			}
		}
		if oldPrice != lockedProduct.SellingPrice {
			history := models.ProductPriceHistory{ProductID: lockedProduct.ID, UserID: &user.ID, PriceType: "selling", OldPrice: &oldPrice, NewPrice: lockedProduct.SellingPrice}
			if err := model.Create(ctx, &history); err != nil {
				return err
			}
		}
		if oldCost != lockedProduct.CostPrice {
			history := models.ProductPriceHistory{ProductID: lockedProduct.ID, UserID: &user.ID, PriceType: "cost", OldPrice: &oldCost, NewPrice: lockedProduct.CostPrice}
			if err := model.Create(ctx, &history); err != nil {
				return err
			}
		}
		return setOutletStock(ctx, &lockedProduct, outlet.ID, user.ID, form.StockQuantity, "Penyesuaian stok dari halaman produk")
	}); err != nil {
		if newImagePath != nil {
			_ = storage.Use("product-images").Delete(r, *newImagePath)
		}
		if domain, ok := err.(productUpdateError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	if newImagePath != nil && oldImagePath != nil {
		_ = storage.Use("product-images").Delete(r, *oldImagePath)
	}
	return web.Redirect("/products")
}

func setOutletStock(ctx context.Context, product *models.Product, outletID, userID int64, desired numeric.Decimal, reason string) error {
	now := time.Now()
	if _, err := db.Table("inventories").InsertOrIgnore(ctx, db.Values{
		"product_id": product.ID, "outlet_id": outletID, "quantity": numeric.FromInt(0),
		"average_unit_cost": numeric.FromInt(0), "created_at": now, "updated_at": now,
	}); err != nil {
		return err
	}
	stock, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outletID).LockForUpdate().First[models.Inventory](ctx)
	if err != nil {
		return err
	}
	before := stock.Quantity
	difference := desired.Sub(before)
	if difference.Sign() == 0 {
		return nil
	}
	if product.TracksExpiry {
		return productUpdateError{"stock_quantity", "Perubahan stok produk dengan batch kedaluwarsa harus dicatat melalui pergerakan stok agar lot tetap akurat."}
	}
	unitCost := stock.AverageUnitCost
	newCost := numeric.FromInt(product.CostPrice)
	if difference.Sign() > 0 {
		unitCost = newCost
		if before.Sign() == 0 || stock.AverageUnitCost.Sign() == 0 {
			stock.AverageUnitCost = newCost
		} else if desired.Sign() > 0 {
			stock.AverageUnitCost = before.Mul(stock.AverageUnitCost).Add(difference.Mul(newCost)).Div(desired, 4)
		}
	}
	stock.Quantity, stock.UpdatedAt = desired, now
	if err := model.Save(ctx, &stock); err != nil {
		return err
	}
	if err := model.Create(ctx, &models.InventoryMovement{
		ProductID: product.ID, OutletID: outletID, UserID: &userID, Kind: "product_stock_set",
		QuantityBefore: before, QuantityChange: difference, QuantityAfter: desired, UnitCost: unitCost,
		ReferenceType: stringPointer("product"), ReferenceID: &product.ID, Reason: &reason,
	}); err != nil {
		return err
	}
	log := models.AuditLog{UserID: &userID, OutletID: &outletID, Event: "products.stock_adjusted", SubjectType: stringPointer("product"), SubjectID: &product.ID,
		Details: map[string]any{"quantity_before": before.String(), "quantity_after": desired.String(), "reason": reason}}
	return model.Create(ctx, &log)
}

func validateExpiryTrackingChange(ctx context.Context, product models.Product, tracksExpiry bool) error {
	if product.TracksExpiry == tracksExpiry {
		return nil
	}
	if product.TracksExpiry {
		hasBatches, err := db.Table("inventory_batches").WhereEq("product_id", product.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if hasBatches {
			return productUpdateError{"tracks_expiry", "Pelacakan batch tidak dapat dinonaktifkan setelah lot pernah dicatat."}
		}
		return nil
	}
	hasSales, err := db.Table("sale_items").WhereEq("product_id", product.ID).Exists(ctx)
	if err != nil {
		return err
	}
	if hasSales {
		return productUpdateError{"tracks_expiry", "Pelacakan batch hanya dapat diaktifkan sebelum produk memiliki riwayat penjualan."}
	}
	inventories, err := db.Table("inventories").WhereEq("product_id", product.ID).LockForUpdate().Get[models.Inventory](ctx)
	if err != nil {
		return err
	}
	batches, err := db.Table("inventory_batches").WhereEq("product_id", product.ID).LockForUpdate().Get[models.InventoryBatch](ctx)
	if err != nil {
		return err
	}
	batchTotals := make(map[int64]numeric.Decimal, len(inventories))
	for _, batch := range batches {
		if batch.ExpiresOn == nil {
			return productUpdateError{"tracks_expiry", "Setiap lot harus memiliki tanggal kedaluwarsa sebelum fitur ini diaktifkan."}
		}
		batchTotals[batch.OutletID] = batchTotals[batch.OutletID].Add(batch.Quantity)
	}
	for _, stock := range inventories {
		if !stock.Quantity.Equal(batchTotals[stock.OutletID]) {
			return productUpdateError{"tracks_expiry", "Saldo stok setiap outlet harus sama dengan total lot sebelum pelacakan batch diaktifkan."}
		}
		delete(batchTotals, stock.OutletID)
	}
	for _, quantity := range batchTotals {
		if quantity.Sign() != 0 {
			return productUpdateError{"tracks_expiry", "Saldo stok setiap outlet harus sama dengan total lot sebelum pelacakan batch diaktifkan."}
		}
	}
	return nil
}

func stringPointer(value string) *string { return &value }

func Archive(r *web.Request) *web.Response {
	_, outlet, denied := authorize(r, "products.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("product")
	if err != nil || id < 1 {
		return web.Abort(404)
	}
	product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).WhereNull("deleted_at").Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	product.IsActive = false
	if err := model.Save(r, &product); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/products")
}

func authorize(r *web.Request, permission string) (*models.User, models.Outlet, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, models.Outlet{}, web.Abort(401)
	}
	selected, _ := r.Session().Value[int64]("active_outlet_id")
	outlet, err := models.OutletForUser(r, user.ID, selected)
	if err != nil {
		return nil, models.Outlet{}, web.Abort(403)
	}
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, permission)
	if err != nil {
		return nil, models.Outlet{}, web.Fail(err)
	}
	if !allowed {
		return nil, models.Outlet{}, web.Abort(403)
	}
	return user, outlet, nil
}

func hasPermission(r *web.Request, userID, outletID int64, permission string) bool {
	allowed, err := models.HasPermissionAtOutlet(r, userID, outletID, permission)
	return err == nil && allowed
}

func validateReferences(r *web.Request, businessID int64, form *ProductForm, editingID int64, existing *models.Product) *web.Response {
	if form.CategoryID != nil {
		exists, err := db.Table("categories").WhereEq("business_id", businessID).WhereEq("id", *form.CategoryID).WhereEq("is_active", true).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			return web.InvalidErrors(fieldError("category_id", "Kategori tidak tersedia untuk bisnis ini."))
		}
	}
	if form.BrandID != nil {
		query := db.Table("brands").WhereEq("business_id", businessID).WhereEq("id", *form.BrandID)
		if existing == nil || existing.BrandID == nil || *existing.BrandID != *form.BrandID {
			query = query.WhereEq("is_active", true)
		}
		exists, err := query.Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			return web.InvalidErrors(fieldError("brand_id", "Merek tidak tersedia untuk produk baru."))
		}
	}
	if form.UnitID != nil {
		query := db.Table("units").WhereEq("business_id", businessID).WhereEq("id", *form.UnitID)
		if existing == nil || existing.UnitID == nil || *existing.UnitID != *form.UnitID {
			query = query.WhereEq("is_active", true)
		}
		exists, err := query.Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			return web.InvalidErrors(fieldError("unit_id", "Satuan tidak tersedia untuk produk baru."))
		}
	}
	if form.ParentProductID == nil {
		if form.VariantLabel != "" {
			return web.InvalidErrors(fieldError("variant_label", "Pilih produk induk untuk menetapkan label varian."))
		}
		return nil
	}
	if *form.ParentProductID == editingID || form.VariantLabel == "" {
		return web.InvalidErrors(fieldError("variant_label", "Produk varian wajib memiliki induk dan label varian."))
	}
	if editingID > 0 {
		hasVariants, err := db.Table("products").WhereEq("parent_product_id", editingID).WhereNull("deleted_at").Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if hasVariants {
			return web.InvalidErrors(fieldError("parent_product_id", "Produk yang memiliki varian tidak dapat dijadikan varian."))
		}
	}
	parent, err := model.Query[models.Product]().WhereEq("business_id", businessID).WhereEq("is_active", true).
		WhereNull("deleted_at").WhereNull("parent_product_id").Find(r, *form.ParentProductID)
	if err != nil {
		return web.InvalidErrors(fieldError("parent_product_id", "Produk induk tidak tersedia untuk bisnis ini."))
	}
	form.Name = parent.Name
	return nil
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func fieldError(field, message string) validation.Errors {
	return validation.Errors{{Field: field, Messages: []string{message}}}
}
