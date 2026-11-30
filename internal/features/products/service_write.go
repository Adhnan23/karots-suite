package products

import (
	"context"
	"database/sql"
	"errors"
	"github.com/lib/pq"
	"strings"

	"karots-suite/internal/apperr"
	appdb "karots-suite/internal/db"
	"karots-suite/internal/features/stock"
	"karots-suite/internal/money"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

func (s *Service) Create(ctx context.Context, in CreateInput) (*Product, error) {
	id, err := CreateTx(ctx, s.db, in)
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// CreateTx is Create on the caller's handle (a tx, when the new product is one
// part of a bigger change — a loose version makes its conversion alongside).
func CreateTx(ctx context.Context, q appdb.Queryer, in CreateInput) (int64, error) {
	w, err := toWriteRow(in)
	if err != nil {
		return 0, err
	}
	id, err := NewRepository(q).Insert(ctx, w)
	if err != nil {
		return 0, mapWriteErr(err)
	}
	return id, nil
}

// QuickInput is a till-side quick-add: the cashier hit an item that isn't in the
// catalog and must still sell it. Only name + price are required; the barcode is
// optional (scanned, generated, or left for the admin).
type QuickInput struct {
	Name    string `json:"name"    form:"name"`
	Price   string `json:"price"   form:"price"`
	Qty     string `json:"qty"     form:"qty"`
	Barcode string `json:"barcode" form:"barcode"`
	UnitID  int64  `json:"unit_id" form:"unit_id"`
}

// QuickCreate makes a minimal, sellable product on the fly and seeds its stock to
// the quantity being sold, so the imminent sale nets it back to zero ("count
// later"). It is flagged needs_review and stamped with the cashier (created_by) so
// the admin can finish it (real category, unit, cost) from the review queue. The
// whole thing — product row, opening batch, stock bump and audit movement — runs
// in one transaction. cost_price is 0 (a placeholder corrected during review).
func (s *Service) QuickCreate(ctx context.Context, in QuickInput, userID int64) (*Product, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, apperr.Validation("item name is required")
	}
	price, err := money.Parse(in.Price)
	if err != nil || price.IsNegative() {
		return nil, apperr.Validation("price must be a non-negative amount")
	}
	qty, err := money.Parse(in.Qty)
	if err != nil || qty.LessThanOrEqual(decimal.Zero) {
		qty = decimal.NewFromInt(1)
	}

	var newID int64
	err = appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		catID, err := ensureUncategorized(ctx, tx)
		if err != nil {
			return apperr.Internal("failed to resolve category", err)
		}
		unitID := in.UnitID
		if unitID <= 0 {
			unitID, err = defaultUnitID(ctx, tx)
			if err != nil {
				return apperr.Internal("failed to resolve unit", err)
			}
		}
		repo := NewRepository(tx)
		id, err := repo.Insert(ctx, writeRow{
			Name:        name,
			Barcode:     nullStr(in.Barcode),
			CategoryID:  catID,
			UnitID:      unitID,
			Cost:        decimal.Zero,
			Selling:     price,
			Wholesale:   decimal.Zero,
			Tax:         decimal.Zero,
			NeedsReview: true,
			CreatedBy:   &userID,
		})
		if err != nil {
			return mapWriteErr(err)
		}
		// Seed stock = qty so the upcoming sale nets it to 0. A product-insert
		// trigger already created the stock row at 0; bump it and open a costing
		// batch + audit movement, mirroring a manual stock adjustment.
		stk := stock.NewRepository(tx)
		if err := stk.Increment(ctx, id, qty); err != nil {
			return apperr.Internal("failed to seed stock", err)
		}
		if _, err := stk.InsertBatch(ctx, stock.NewBatch{
			ProductID: id, Quantity: qty, CostPrice: decimal.Zero, Source: "opening",
		}); err != nil {
			return apperr.Internal("failed to open stock batch", err)
		}
		note := "quick-add opening (count pending)"
		if err := stk.InsertMovement(ctx, stock.MovementInput{
			ProductID: id, Type: stock.MoveAdjust, Quantity: qty, UserID: userID, Note: &note,
		}); err != nil {
			return apperr.Internal("failed to record stock movement", err)
		}
		newID = id
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, newID)
}

// NeedsReview lists the products awaiting admin review (quick-added at the till).
func (s *Service) NeedsReview(ctx context.Context) ([]Product, error) {
	notes, ids := pluginReviews(ctx)
	rows, err := s.repo.ListNeedsReview(ctx, ids)
	if err != nil {
		return nil, apperr.Internal("failed to list items needing review", err)
	}
	for i := range rows {
		rows[i].ReviewNotes = notes[rows[i].ID]
	}
	return rows, nil
}

// pluginReviews is every plugin's products for Items to review (REV-1). Best-effort: a plugin that fails
// adds nothing, never breaks core's list.
func pluginReviews(ctx context.Context) (map[int64][]ReviewNote, []int64) {
	if ReviewSource == nil {
		return nil, nil
	}
	notes, err := ReviewSource(ctx)
	if err != nil {
		return nil, nil
	}
	ids := make([]int64, 0, len(notes))
	for id := range notes {
		ids = append(ids, id)
	}
	return notes, ids
}

// CountNeedsReview powers the admin-panel badge.
func (s *Service) CountNeedsReview(ctx context.Context) (int, error) {
	_, ids := pluginReviews(ctx)
	n, err := s.repo.CountNeedsReview(ctx, ids)
	if err != nil {
		return 0, apperr.Internal("failed to count items needing review", err)
	}
	return n, nil
}

// CountByPreferredSupplier is how many products default to this supplier.
func (s *Service) CountByPreferredSupplier(ctx context.Context, supplierID int64) (int, error) {
	n, err := s.repo.CountByPreferredSupplier(ctx, supplierID)
	if err != nil {
		return 0, apperr.Internal("failed to count supplier's products", err)
	}
	return n, nil
}

// ReassignPreferredSupplier moves every product defaulting to one supplier over
// to another — for when a company changes the distributor behind the same goods.
func (s *Service) ReassignPreferredSupplier(ctx context.Context, fromID, toID int64) (int64, error) {
	if fromID <= 0 || toID <= 0 {
		return 0, apperr.Validation("pick both suppliers")
	}
	if fromID == toID {
		return 0, apperr.Validation("pick a different supplier to move to")
	}
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, apperr.Internal("failed to reassign products", err)
	}
	defer tx.Rollback() //nolint:errcheck
	n, err := NewRepository(tx).ReassignPreferredSupplier(ctx, fromID, toID)
	if err != nil {
		return 0, apperr.Internal("failed to reassign products", err)
	}
	// Plugins' rules for that supplier move along (SUP-11, PPF-13).
	if SupplierMoveHook != nil {
		if err := SupplierMoveHook(ctx, tx, fromID, toID); err != nil {
			return 0, apperr.Internal("failed to move the supplier's rules", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, apperr.Internal("failed to reassign products", err)
	}
	return n, nil
}

// SetSupplierIfNone gives a product with no preferred supplier this one; one it
// already has stays.
func (s *Service) SetSupplierIfNone(ctx context.Context, productID, supplierID int64) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE products SET preferred_supplier_id = $1 WHERE id = $2 AND preferred_supplier_id IS NULL`, supplierID, productID); err != nil {
		return apperr.Internal("failed to set the supplier", err)
	}
	return nil
}

// SetCost updates a product's cost price (stock-take opening-stock valuation).
func (s *Service) SetCost(ctx context.Context, id int64, cost decimal.Decimal) error {
	if cost.IsNegative() {
		return apperr.Validation("cost must be a non-negative amount")
	}
	if err := s.repo.SetCost(ctx, id, cost); err != nil {
		return apperr.Internal("failed to update cost", err)
	}
	return nil
}

// SetPrices updates a product's selling and wholesale prices (bulk set from the
// stock-take screen / count-sheet import). Both must be non-negative.
func (s *Service) SetPrices(ctx context.Context, id int64, selling, wholesale decimal.Decimal) error {
	if selling.IsNegative() || wholesale.IsNegative() {
		return apperr.Validation("prices must be non-negative amounts")
	}
	if err := s.repo.SetPrices(ctx, id, selling, wholesale); err != nil {
		return apperr.Internal("failed to update prices", err)
	}
	return nil
}

// MarkReviewed clears the review flag once the admin has finished an item.
func (s *Service) MarkReviewed(ctx context.Context, id int64) error {
	if err := s.repo.ClearReview(ctx, id); err != nil {
		return apperr.Internal("failed to mark reviewed", err)
	}
	if ReviewClear != nil { // REV-2: the plugins clear their own
		if err := ReviewClear(ctx, id); err != nil {
			return apperr.Internal("failed to mark reviewed", err)
		}
	}
	return nil
}

// BackfillCost corrects the placeholder cost 0 on a product's past sale lines once
// a real cost is known, so historical COGS/profit are accurate. Returns how many
// lines were corrected.
func (s *Service) BackfillCost(ctx context.Context, productID int64, costStr string) (int64, error) {
	cost, err := money.Parse(costStr)
	if err != nil || cost.IsNegative() {
		return 0, apperr.Validation("cost must be a non-negative amount")
	}
	n, err := s.repo.BackfillZeroCost(ctx, productID, cost)
	if err != nil {
		return 0, apperr.Internal("failed to backfill cost", err)
	}
	return n, nil
}

func (s *Service) Update(ctx context.Context, id int64, in UpdateInput) (*Product, error) {
	w, err := toWriteRow(in)
	if err != nil {
		return nil, err
	}
	// One transaction: a main barcode swapped with one of its own extras is several
	// statements, and half of it would drop a code that still has to scan.
	if err := appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		if err := unitFits(ctx, tx, id, w.UnitID); err != nil {
			return err
		}
		return NewRepository(tx).Update(ctx, id, w)
	}); err != nil {
		if _, ok := apperr.As(err); ok {
			return nil, err
		}
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("product")
		}
		return nil, mapWriteErr(err)
	}
	// "Apply this price to the stock I already have." Without it a price change
	// only reaches stock that arrives later, and the lots on the shelf keep
	// selling at what they were stickered at.
	if in.RepriceStock {
		if err := stock.NewRepository(s.db).ClearBatchPrices(ctx, id); err != nil {
			return nil, apperr.Internal("failed to reprice stock on hand", err)
		}
	}
	return s.Get(ctx, id)
}

// Rename changes only a product's name, leaving every other field untouched.
//
// A narrow operation on purpose: callers that hold a product id but not a full
// UpdateInput (a plugin renaming a hidden service product it owns)
// would otherwise have to reconstruct every field from a Product and convert the
// decimals back to strings, which loses precision and silently drops anything
// added to the input struct later.
func (s *Service) Rename(ctx context.Context, id int64, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return apperr.Validation("product name is required")
	}
	if err := s.repo.Rename(ctx, id, name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.NotFound("product")
		}
		return mapWriteErr(err)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		return apperr.NotFound("product")
	}
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return apperr.Internal("failed to delete product", err)
	}
	return nil
}

// Reactivate re-enables a disabled product.
func (s *Service) Reactivate(ctx context.Context, id int64) error {
	if err := s.repo.Reactivate(ctx, id); err != nil {
		return apperr.Internal("failed to reactivate product", err)
	}
	return nil
}

func toWriteRow(in CreateInput) (writeRow, error) {
	cost, err := money.Parse(in.CostPrice)
	if err != nil {
		return writeRow{}, apperr.Validation("cost price is not a valid amount")
	}
	sell, err := money.Parse(in.SellingPrice)
	if err != nil {
		return writeRow{}, apperr.Validation("selling price is not a valid amount")
	}
	whole, err := money.Parse(in.WholesalePrice)
	if err != nil {
		return writeRow{}, apperr.Validation("wholesale price is not a valid amount")
	}
	tax, err := money.Parse(in.TaxRate)
	if err != nil {
		return writeRow{}, apperr.Validation("tax rate is not a valid number")
	}
	return writeRow{
		Name:              strings.TrimSpace(in.Name),
		NameLocal:         nullStr(deref(in.NameLocal)),
		Barcode:           nullStr(deref(in.Barcode)),
		CategoryID:        in.CategoryID,
		UnitID:            in.UnitID,
		Cost:              cost,
		Selling:           sell,
		Wholesale:         whole,
		Tax:               tax,
		Reorder:           in.ReorderLevel,
		ReorderAuto:       in.ReorderAuto,
		ReorderStart:      in.ReorderStart,
		TrackSerial:       in.TrackSerial,
		WarrantyMonths:    in.WarrantyMonths,
		IsService:         in.IsService,
		Ingredient:        in.Ingredient,
		NotForSale:        in.NotForSale,
		Picture:           in.PictureURL,
		PreferredSupplier: nilIfZero(in.PreferredSupplierID),
	}, nil
}

// nilIfZero maps a 0 (or nil) supplier id to nil. The product form's "— none —"
// option posts an empty value, which the form binder turns into a *int64 of 0;
// stored as-is that 0 violates the preferred_supplier_id foreign key. Treating 0
// as "no supplier" keeps the field genuinely optional (create products first,
// attach a supplier later).
func nilIfZero(p *int64) *int64 {
	if p == nil || *p == 0 {
		return nil
	}
	return p
}

// seedOpeningStock books a sheet's opening stock the way any stock comes in
// (stock.AddStock): one opening lot at the sheet's cost (blank = the product's)
// and one adjust movement worth it — within the caller's transaction.
func seedOpeningStock(ctx context.Context, tx *sqlx.Tx, productID int64, qty, cost decimal.Decimal, userID int64) error {
	_, err := stock.NewRepository(tx).AddStock(ctx, stock.AddStockInput{ProductID: productID, Qty: qty.String(),
		Cost: cost.String(), Source: "opening", Note: "CSV import opening stock"}, userID)
	return err
}

func mapWriteErr(err error) error {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "products_barcode_key") || strings.Contains(msg, "barcode"):
		return apperr.Conflict("a product with that barcode already exists")
	case strings.Contains(msg, "foreign key") && strings.Contains(msg, "category"):
		return apperr.Validation("selected category does not exist")
	case strings.Contains(msg, "foreign key") && strings.Contains(msg, "unit"):
		return apperr.Validation("selected unit does not exist")
	default:
		return apperr.Internal("failed to save product", err)
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ensureUncategorized returns the id of the "Uncategorized" category, creating it
// once if it doesn't exist. Quick-added items land here until an admin recategorizes
// them during review.
func ensureUncategorized(ctx context.Context, tx *sqlx.Tx) (int64, error) {
	var id int64
	err := tx.GetContext(ctx, &id, `SELECT id FROM categories WHERE name = 'Uncategorized' LIMIT 1`)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	err = tx.GetContext(ctx, &id,
		`INSERT INTO categories (name, parent_id) VALUES ('Uncategorized', NULL) RETURNING id`)
	return id, err
}

// defaultUnitID is the shop's default unit for quick-added items (Units page),
// otherwise the lowest-id unit.
func defaultUnitID(ctx context.Context, tx *sqlx.Tx) (int64, error) {
	var id int64
	err := tx.GetContext(ctx, &id,
		`SELECT id FROM units ORDER BY is_default DESC, id ASC LIMIT 1`)
	return id, err
}

// unitFits refuses moving a product to a whole unit while it holds a fraction, or
// to a decimal unit while it has packs (packs are whole units) — STK-18, user
// 2026-11-19. Count it whole, or remove its packs, first.
func unitFits(ctx context.Context, tx *sqlx.Tx, productID, unitID int64) error {
	var p struct {
		Changed  bool `db:"changed"`
		Decimal  bool `db:"allow_decimal"`
		Fraction bool `db:"fraction"`
		Packs    bool `db:"packs"`
	}
	if err := tx.GetContext(ctx, &p, `
		SELECT pr.unit_id <> $2 AS changed, u.allow_decimal,
		       COALESCE((SELECT quantity <> trunc(quantity) FROM stock WHERE product_id = pr.id), false) AS fraction,
		       EXISTS (SELECT 1 FROM product_packs WHERE product_id = pr.id) AS packs
		FROM products pr, units u WHERE pr.id = $1 AND u.id = $2`, productID, unitID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil // a missing product or unit is reported by the update itself
		}
		return apperr.Internal("failed to check the unit", err)
	}
	switch {
	case !p.Changed:
		return nil
	case !p.Decimal && p.Fraction:
		return apperr.Validation("it holds part of one now — count it in whole units first, then change its unit")
	case p.Decimal && p.Packs:
		return apperr.Validation("it is sold by the pack, and packs need whole units — remove its packs first")
	}
	return nil
}

// SetNotForSale marks stocked products as used in the shop, never offered to
// sell (SALE-57), or sellable again; services are left alone (they are what
// a shop sells). Answers how many changed.
func (s *Service) SetNotForSale(ctx context.Context, ids []int64, on bool) (int, error) {
	if len(ids) == 0 {
		return 0, apperr.Validation("pick at least one product")
	}
	res, err := s.db.ExecContext(ctx, `UPDATE products SET not_for_sale = $2
		WHERE id = ANY($1) AND NOT is_service AND not_for_sale <> $2`, pq.Array(ids), on)
	if err != nil {
		return 0, apperr.Internal("failed to save not for sale", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// SetServiceTx changes a service's name, price and category on the caller's
// transaction (a plugin saving a dish and its recipe together). Only services.
func SetServiceTx(ctx context.Context, q appdb.Queryer, id int64, name string, price decimal.Decimal, categoryID int64) error {
	res, err := q.ExecContext(ctx, `UPDATE products SET name = $2, selling_price = $3, category_id = $4
		WHERE id = $1 AND is_service`, id, name, price, categoryID)
	if err != nil {
		return mapWriteErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.NotFound("service")
	}
	return nil
}
