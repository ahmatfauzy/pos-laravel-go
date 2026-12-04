package inventory

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sort"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Adjustment struct {
	ProductID   int64           `json:"product_id"`
	Kind        string          `json:"kind"`
	Quantity    numeric.Decimal `json:"quantity"`
	UnitCost    int64           `json:"unit_cost"`
	Reason      string          `json:"reason"`
	BatchNumber string          `json:"batch_number"`
	ExpiresOn   string          `json:"expires_on"`
}

type TransferItemInput struct {
	ProductID int64           `json:"product_id"`
	Quantity  numeric.Decimal `json:"quantity"`
}

type TransferForm struct {
	DestinationOutletID int64               `json:"destination_outlet_id"`
	Reason              string              `json:"reason"`
	Items               []TransferItemInput `json:"items"`
}

type OpnameItemInput struct {
	ProductID   int64           `json:"product_id"`
	Quantity    numeric.Decimal `json:"quantity"`
	BatchNumber string          `json:"batch_number"`
	ExpiresOn   string          `json:"expires_on"`
}

type BatchView struct {
	ID          int64           `json:"id"`
	ProductID   int64           `json:"product_id"`
	ProductName string          `json:"product_name"`
	SKU         string          `json:"sku"`
	BatchNumber *string         `json:"batch_number"`
	ExpiresOn   *time.Time      `json:"expires_on"`
	Quantity    numeric.Decimal `json:"quantity"`
}

type OpnameForm struct {
	Reason string            `json:"reason"`
	Items  []OpnameItemInput `json:"items"`
}

func (f *TransferForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DestinationOutletID, rule.Required, rule.Min(1)),
		rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)),
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(100)),
	)
}

func (f *OpnameForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)),
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(100)),
	)
}

func (f *Adjustment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.Kind, rule.Required, rule.In("in", "out")),
		rule.Field(&f.Quantity, rule.Required, rule.Numeric, rule.Min(0)),
		rule.Field(&f.UnitCost, rule.Min(0)),
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "inventory.view")
	if denied != nil {
		return denied
	}
	rows, err := db.Table("inventories as i").Join("products as p", "p.id", "=", "i.product_id").
		WhereEq("p.business_id", outlet.BusinessID).WhereEq("p.is_active", true).WhereNull("p.deleted_at").WhereEq("i.outlet_id", outlet.ID).
		Select("i.id as id", "i.product_id as product_id", "i.outlet_id as outlet_id", "i.quantity as quantity", "i.average_unit_cost as average_unit_cost", "i.created_at as created_at", "i.updated_at as updated_at").
		OrderBy("p.name").Get[models.Inventory](r)
	if err != nil {
		return web.Fail(err)
	}
	batches, err := db.Table("inventory_batches as b").Join("products as p", "p.id", "=", "b.product_id").
		WhereEq("p.business_id", outlet.BusinessID).WhereEq("p.tracks_expiry", true).WhereEq("b.outlet_id", outlet.ID).
		WhereGt("b.quantity", numeric.FromInt(0)).Select("b.id as id", "b.product_id as product_id", "p.name as product_name", "p.sku as sku",
		"b.batch_number as batch_number", "b.expires_on as expires_on", "b.quantity as quantity").OrderBy("b.expires_on").OrderBy("b.id").Get[BatchView](r)
	if err != nil {
		return web.Fail(err)
	}
	products, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).WhereEq("stock_tracked", true).WhereNull("deleted_at").OrderBy("name").Get[models.Product](r)
	if err != nil {
		return web.Fail(err)
	}
	accessible, err := models.AccessibleOutlets(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	destinations := make([]models.Outlet, 0, len(accessible))
	for _, candidate := range accessible {
		if candidate.ID != outlet.ID && candidate.BusinessID == outlet.BusinessID {
			destinations = append(destinations, candidate)
		}
	}
	movements, err := db.Table("inventory_movements as m").Join("products as p", "p.id", "=", "m.product_id").WhereEq("m.outlet_id", outlet.ID).
		Select("m.id as id", "m.product_id as product_id", "m.outlet_id as outlet_id", "m.user_id as user_id", "m.kind as kind", "m.quantity_before as quantity_before", "m.quantity_change as quantity_change", "m.quantity_after as quantity_after", "m.unit_cost as unit_cost", "m.reference_type as reference_type", "m.reference_id as reference_id", "m.reason as reason", "m.created_at as created_at").
		OrderByDesc("m.id").Limit(30).Get[models.InventoryMovement](r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Inventory/Index", inertia.Props{"inventories": rows, "products": products, "movements": movements, "batches": batches, "transferOutlets": destinations, "canManage": canManage(r, user.ID, outlet.ID)})
}

func Transfer(r *web.Request) *web.Response {
	user, source, denied := authorize(r, "inventory.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[TransferForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Reason = strings.TrimSpace(form.Reason)
	if form.DestinationOutletID == source.ID || form.DestinationOutletID < 1 || len(form.Items) == 0 {
		return web.Invalid("destination_outlet_id", "Pilih outlet tujuan yang berbeda dan minimal satu produk.")
	}
	destination, err := model.Query[models.Outlet]().WhereEq("business_id", source.BusinessID).WhereEq("is_active", true).Find(r, form.DestinationOutletID)
	if err != nil {
		return web.Abort(404)
	}
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, destination.ID, "inventory.manage")
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(403)
	}
	seen := make(map[int64]bool, len(form.Items))
	for _, item := range form.Items {
		if item.ProductID < 1 || item.Quantity.Sign() <= 0 || item.Quantity.Scale() > 3 || seen[item.ProductID] {
			return web.Invalid("items", "Produk harus unik dan kuantitas harus positif dengan maksimal 3 angka desimal.")
		}
		seen[item.ProductID] = true
	}
	sort.Slice(form.Items, func(i, j int) bool { return form.Items[i].ProductID < form.Items[j].ProductID })
	var transfer models.StockTransfer
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		transferNumber, err := randomTransferNumber()
		if err != nil {
			return err
		}
		transfer = models.StockTransfer{Number: transferNumber, BusinessID: source.BusinessID, SourceOutletID: source.ID,
			DestinationOutletID: destination.ID, CreatedBy: user.ID, Status: "completed", Reason: form.Reason, TransferredAt: time.Now()}
		if err := model.Create(ctx, &transfer); err != nil {
			return err
		}
		for _, input := range form.Items {
			product, err := model.Query[models.Product]().WhereEq("business_id", source.BusinessID).WhereEq("is_active", true).
				WhereEq("stock_tracked", true).WhereNull("deleted_at").LockForUpdate().Find(ctx, input.ProductID)
			if err != nil {
				return inventoryError{"items", "Produk tidak tersedia atau stoknya tidak dilacak."}
			}
			sourceStock, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", source.ID).LockForUpdate().First[models.Inventory](ctx)
			if err != nil || sourceStock.Quantity.Cmp(input.Quantity) < 0 {
				return inventoryError{"items", "Stok outlet asal tidak mencukupi untuk " + product.Name + "."}
			}
			var allocations []actions.BatchAllocation
			if product.TracksExpiry {
				allocations, err = actions.ConsumeExpiryBatches(ctx, product.ID, source.ID, input.Quantity)
				if err != nil {
					return inventoryError{"items", err.Error()}
				}
			}
			now := time.Now()
			_, err = db.Table("inventories").InsertOrIgnore(ctx, db.Values{"product_id": product.ID, "outlet_id": destination.ID,
				"quantity": numeric.FromInt(0), "average_unit_cost": numeric.FromInt(0), "created_at": now, "updated_at": now})
			if err != nil {
				return err
			}
			destinationStock, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", destination.ID).LockForUpdate().First[models.Inventory](ctx)
			if err != nil {
				return err
			}
			unitCost := sourceStock.AverageUnitCost
			if unitCost.Sign() == 0 {
				unitCost = numeric.FromInt(product.CostPrice)
			}
			sourceBefore := sourceStock.Quantity
			sourceStock.Quantity = sourceStock.Quantity.Sub(input.Quantity)
			sourceStock.UpdatedAt = now
			if err := model.Save(ctx, &sourceStock); err != nil {
				return err
			}
			destinationBefore := destinationStock.Quantity
			combinedQuantity := destinationBefore.Add(input.Quantity)
			combinedValue := destinationBefore.Mul(destinationStock.AverageUnitCost).Add(input.Quantity.Mul(unitCost))
			destinationStock.Quantity = combinedQuantity
			if combinedQuantity.Sign() > 0 {
				destinationStock.AverageUnitCost = combinedValue.Div(combinedQuantity, 4)
			}
			destinationStock.UpdatedAt = now
			if err := model.Save(ctx, &destinationStock); err != nil {
				return err
			}
			item := models.StockTransferItem{StockTransferID: transfer.ID, ProductID: product.ID, Quantity: input.Quantity, UnitCost: unitCost}
			if err := model.Create(ctx, &item); err != nil {
				return err
			}
			for _, allocation := range allocations {
				batch := models.InventoryBatch{ProductID: product.ID, OutletID: destination.ID, PurchaseOrderItemID: allocation.Batch.PurchaseOrderItemID,
					GoodsReceiptItemID: allocation.Batch.GoodsReceiptItemID,
					BatchNumber:        allocation.Batch.BatchNumber, ExpiresOn: allocation.Batch.ExpiresOn, Quantity: allocation.Quantity, UnitCost: allocation.Batch.UnitCost}
				if err := model.Create(ctx, &batch); err != nil {
					return err
				}
			}
			for _, movement := range []models.InventoryMovement{
				{ProductID: product.ID, OutletID: source.ID, UserID: &user.ID, Kind: "transfer_out", QuantityBefore: sourceBefore, QuantityChange: input.Quantity.Neg(), QuantityAfter: sourceStock.Quantity, UnitCost: unitCost, ReferenceType: stringPtr("stock_transfer"), ReferenceID: &transfer.ID, Reason: &form.Reason},
				{ProductID: product.ID, OutletID: destination.ID, UserID: &user.ID, Kind: "transfer_in", QuantityBefore: destinationBefore, QuantityChange: input.Quantity, QuantityAfter: destinationStock.Quantity, UnitCost: unitCost, ReferenceType: stringPtr("stock_transfer"), ReferenceID: &transfer.ID, Reason: &form.Reason},
			} {
				if err := model.Create(ctx, &movement); err != nil {
					return err
				}
			}
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &source.ID, Event: "inventory.transfer.completed", SubjectType: stringPtr("stock_transfer"), SubjectID: &transfer.ID,
			Details: map[string]any{"number": transfer.Number, "destination_outlet_id": destination.ID, "items": len(form.Items)}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(inventoryError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/inventory")
}

func Opname(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "inventory.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[OpnameForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Reason = strings.TrimSpace(form.Reason)
	if form.Reason == "" || len(form.Items) == 0 {
		return web.Invalid("items", "Pilih produk yang dihitung dan isi alasan opname.")
	}
	seen := make(map[int64]bool, len(form.Items))
	for _, item := range form.Items {
		if item.ProductID < 1 || item.Quantity.Sign() < 0 || item.Quantity.Scale() > 3 || seen[item.ProductID] {
			return web.Invalid("items", "Produk harus unik dan jumlah fisik tidak boleh negatif, maksimal 3 angka desimal.")
		}
		seen[item.ProductID] = true
	}
	sort.Slice(form.Items, func(i, j int) bool { return form.Items[i].ProductID < form.Items[j].ProductID })
	var opname models.StockOpname
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		number, err := randomDocumentNumber("OPN")
		if err != nil {
			return err
		}
		opname = models.StockOpname{Number: number, BusinessID: outlet.BusinessID, OutletID: outlet.ID, CountedBy: user.ID,
			Status: "completed", Reason: form.Reason, CountedAt: time.Now()}
		if err := model.Create(ctx, &opname); err != nil {
			return err
		}
		for _, input := range form.Items {
			product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).
				WhereEq("stock_tracked", true).WhereNull("deleted_at").LockForUpdate().Find(ctx, input.ProductID)
			if err != nil {
				return inventoryError{"items", "Produk tidak tersedia atau stoknya tidak dilacak."}
			}
			now := time.Now()
			_, err = db.Table("inventories").InsertOrIgnore(ctx, db.Values{"product_id": product.ID, "outlet_id": outlet.ID,
				"quantity": numeric.FromInt(0), "average_unit_cost": numeric.FromInt(0), "created_at": now, "updated_at": now})
			if err != nil {
				return err
			}
			stock, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).LockForUpdate().First[models.Inventory](ctx)
			if err != nil {
				return err
			}
			before := stock.Quantity
			difference := input.Quantity.Sub(before)
			unitCost := stock.AverageUnitCost
			if unitCost.Sign() == 0 {
				unitCost = numeric.FromInt(product.CostPrice)
			}
			item := models.StockOpnameItem{StockOpnameID: opname.ID, ProductID: product.ID, ExpectedQuantity: before,
				CountedQuantity: input.Quantity, Difference: difference, UnitCost: unitCost}
			if err := model.Create(ctx, &item); err != nil {
				return err
			}
			if difference.Sign() == 0 {
				continue
			}
			if product.TracksExpiry {
				if difference.Sign() > 0 {
					expiresOn, err := parseExpiryDate(input.ExpiresOn)
					if err != nil {
						return inventoryError{"items", "Tanggal kedaluwarsa wajib diisi untuk tambahan stok produk ini."}
					}
					batchNumber := strings.TrimSpace(input.BatchNumber)
					var batchNumberPointer *string
					if batchNumber != "" {
						batchNumberPointer = &batchNumber
					}
					if err := actions.AddExpiryBatch(ctx, product.ID, outlet.ID, nil, nil, batchNumberPointer, expiresOn, difference, unitCost); err != nil {
						return err
					}
				} else if _, err := actions.ConsumeAnyExpiryBatches(ctx, product.ID, outlet.ID, difference.Neg()); err != nil {
					return inventoryError{"items", err.Error()}
				}
			}
			if difference.Sign() > 0 && stock.AverageUnitCost.Sign() == 0 {
				stock.AverageUnitCost = unitCost
			} else if difference.Sign() > 0 && unitCost.Sign() > 0 {
				stock.AverageUnitCost = before.Mul(stock.AverageUnitCost).Add(difference.Mul(unitCost)).Div(input.Quantity, 4)
			}
			stock.Quantity = input.Quantity
			stock.UpdatedAt = now
			if err := model.Save(ctx, &stock); err != nil {
				return err
			}
			kind := "opname_out"
			if difference.Sign() > 0 {
				kind = "opname_in"
			}
			movement := models.InventoryMovement{ProductID: product.ID, OutletID: outlet.ID, UserID: &user.ID, Kind: kind,
				QuantityBefore: before, QuantityChange: difference, QuantityAfter: input.Quantity, UnitCost: unitCost,
				ReferenceType: stringPtr("stock_opname"), ReferenceID: &opname.ID, Reason: &form.Reason}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "inventory.opname.completed", SubjectType: stringPtr("stock_opname"), SubjectID: &opname.ID,
			Details: map[string]any{"number": opname.Number, "items": len(form.Items), "reason": form.Reason}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(inventoryError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/inventory")
}

func Store(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "inventory.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[Adjustment]()
	if err != nil {
		return web.Fail(err)
	}
	form.Reason = strings.TrimSpace(form.Reason)
	if form.Quantity.Sign() <= 0 || form.Quantity.Scale() > 3 {
		return web.Invalid("quantity", "Kuantitas harus lebih dari 0 dengan maksimal 3 angka desimal.")
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).WhereEq("stock_tracked", true).WhereNull("deleted_at").LockForUpdate().Find(ctx, form.ProductID)
		if err != nil {
			return inventoryError{"product_id", "Produk tidak tersedia atau stoknya tidak dilacak."}
		}
		expiresOn, err := parseExpiryDate(form.ExpiresOn)
		if product.TracksExpiry && form.Kind == "in" && err != nil {
			return inventoryError{"expires_on", "Tanggal kedaluwarsa wajib diisi untuk produk ini."}
		}
		if !product.TracksExpiry && (strings.TrimSpace(form.BatchNumber) != "" || strings.TrimSpace(form.ExpiresOn) != "") {
			return inventoryError{"expires_on", "Aktifkan pelacakan batch pada produk sebelum mencatat kedaluwarsa."}
		}
		now := time.Now()
		_, err = db.Table("inventories").InsertOrIgnore(ctx, db.Values{"product_id": product.ID, "outlet_id": outlet.ID, "quantity": numeric.FromInt(0), "average_unit_cost": numeric.FromInt(0), "created_at": now, "updated_at": now})
		if err != nil {
			return err
		}
		stock, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).LockForUpdate().First[models.Inventory](ctx)
		if err != nil {
			return err
		}
		before := stock.Quantity
		change := form.Quantity
		kind := "adjustment_in"
		if form.Kind == "out" {
			kind = "adjustment_out"
			change = change.Neg()
			if before.Cmp(form.Quantity) < 0 {
				return inventoryError{"quantity", "Stok outlet tidak mencukupi untuk pengeluaran ini."}
			}
			if product.TracksExpiry {
				if _, err := actions.ConsumeAnyExpiryBatches(ctx, product.ID, outlet.ID, form.Quantity); err != nil {
					return inventoryError{"quantity", err.Error()}
				}
			}
		}
		stock.Quantity = before.Add(change)
		if stock.Quantity.Sign() < 0 {
			return inventoryError{"quantity", "Stok tidak boleh menjadi negatif."}
		}
		unitCostInput := form.UnitCost
		if unitCostInput == 0 {
			unitCostInput = product.CostPrice
		}
		if form.Kind == "in" && unitCostInput > 0 {
			oldValue := before.Mul(stock.AverageUnitCost)
			newValue := form.Quantity.Mul(numeric.FromInt(unitCostInput))
			combined := before.Add(form.Quantity)
			stock.AverageUnitCost = oldValue.Add(newValue).Div(combined, 4)
		}
		if form.Kind == "in" && product.TracksExpiry {
			batchNumber := strings.TrimSpace(form.BatchNumber)
			var batchNumberPointer *string
			if batchNumber != "" {
				batchNumberPointer = &batchNumber
			}
			if err := actions.AddExpiryBatch(ctx, product.ID, outlet.ID, nil, nil, batchNumberPointer, expiresOn, form.Quantity, numeric.FromInt(unitCostInput)); err != nil {
				return err
			}
		}
		if err := model.Save(ctx, &stock); err != nil {
			return err
		}
		unitCost := stock.AverageUnitCost
		if unitCostInput > 0 {
			unitCost = numeric.FromInt(unitCostInput)
		}
		reason := form.Reason
		movement := models.InventoryMovement{ProductID: product.ID, OutletID: outlet.ID, UserID: &user.ID,
			Kind: kind, QuantityBefore: before, QuantityChange: change, QuantityAfter: stock.Quantity,
			UnitCost: unitCost, Reason: &reason}
		if err := model.Create(ctx, &movement); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "inventory." + kind, SubjectType: stringPtr("product"), SubjectID: &product.ID,
			Details: map[string]any{"quantity": form.Quantity.String(), "reason": form.Reason}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(inventoryError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/inventory")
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

func canManage(r *web.Request, userID, outletID int64) bool {
	allowed, err := models.HasPermissionAtOutlet(r, userID, outletID, "inventory.manage")
	return err == nil && allowed
}

func stringPtr(value string) *string { return &value }

func parseExpiryDate(value string) (*time.Time, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func randomTransferNumber() (string, error) {
	return randomDocumentNumber("TRF")
}

func randomDocumentNumber(prefix string) (string, error) {
	value := make([]byte, 6)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	location := time.FixedZone("Asia/Jakarta", 7*60*60)
	return prefix + "-" + time.Now().In(location).Format("20060102") + "-" + strings.ToUpper(hex.EncodeToString(value)), nil
}

type inventoryError struct{ field, message string }

func (e inventoryError) Error() string { return e.message }
