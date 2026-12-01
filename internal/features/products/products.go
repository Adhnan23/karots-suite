// Package products is the master catalog: CRUD plus barcode/search lookups used
// by both the admin panel and the cashier terminal.
package products

import (
	"context"
	"time"

	"karots-suite/internal/db"

	"github.com/lib/pq"

	"github.com/shopspring/decimal"
)

type Product struct {
	ID             int64           `db:"id"              json:"id"`
	Name           string          `db:"name"            json:"name"`
	NameLocal      *string         `db:"name_local"      json:"name_local,omitempty"`
	Barcode        *string         `db:"barcode"         json:"barcode,omitempty"`
	CategoryID     int64           `db:"category_id"     json:"category_id"`
	UnitID         int64           `db:"unit_id"         json:"unit_id"`
	CostPrice      decimal.Decimal `db:"cost_price"      json:"cost_price"`
	SellingPrice   decimal.Decimal `db:"selling_price"   json:"selling_price"`
	WholesalePrice decimal.Decimal `db:"wholesale_price" json:"wholesale_price"`
	TaxRate        decimal.Decimal `db:"tax_rate"        json:"tax_rate"`
	ReorderLevel   int             `db:"reorder_level"   json:"reorder_level"`
	// ReorderAuto: the nightly run (internal/features/reorder) sets ReorderLevel,
	// learning from ReorderStart. ReorderCalc is its last result (JSON), both modes.
	ReorderAuto    bool   `db:"reorder_auto"  json:"reorder_auto"`
	ReorderStart   int    `db:"reorder_start" json:"reorder_start"`
	ReorderCalc    []byte `db:"reorder_calc"  json:"-"`
	HasExpiry      bool   `db:"has_expiry"      json:"has_expiry"`
	TrackSerial    bool   `db:"track_serial"    json:"track_serial"`
	WarrantyMonths int    `db:"warranty_months"       json:"warranty_months"`
	IsActive       bool   `db:"is_active"             json:"is_active"`
	IsService      bool   `db:"is_service"            json:"is_service"`
	PassThrough    bool   `db:"pass_through"          json:"pass_through"`
	NeedsReview    bool   `db:"needs_review"          json:"needs_review"`
	// StockFrozen: sales don't touch its stock (the front shelf isn't counted); since StockFrozenAt.
	StockFrozen   bool       `db:"stock_frozen"    json:"stock_frozen"`
	StockFrozenAt *time.Time `db:"stock_frozen_at" json:"stock_frozen_at,omitempty"`
	// PictureURL: the product's picture in uploads/products ("" = none, PIC-1).
	PictureURL string `db:"picture_url" json:"picture_url"`
	// NotForSale: used in the shop, never offered to sell (SALE-57).
	NotForSale          bool      `db:"not_for_sale" json:"not_for_sale"`
	PreferredSupplierID *int64    `db:"preferred_supplier_id" json:"preferred_supplier_id,omitempty"`
	CreatedBy           *int64    `db:"created_by"            json:"created_by,omitempty"`
	CreatedAt           time.Time `db:"created_at"            json:"created_at"`
	// BarcodeScannedAt is when the main barcode was last scanned (nil = never since
	// extra barcodes arrived). MergedIntoID is set on a duplicate a merge retired.
	BarcodeScannedAt *time.Time `db:"barcode_scanned_at" json:"barcode_scanned_at,omitempty"`
	MergedIntoID     *int64     `db:"merged_into_id"     json:"merged_into_id,omitempty"`
	// FamilyID: the family it is a variant of (VAR); OwnPrice / OwnPicture: kept when
	// the family's changes (VAR-5, 7). FamilyName / VariantValues are joined, read-only.
	FamilyID      *int64         `db:"family_id"      json:"family_id,omitempty"`
	OwnPrice      bool           `db:"own_price"      json:"own_price"`
	OwnPicture    bool           `db:"own_picture"    json:"own_picture"`
	FamilyName    *string        `db:"family_name"    json:"family_name,omitempty"`
	VariantValues pq.StringArray `db:"variant_values" json:"variant_values"`
	// Joined, read-only:
	CategoryName          string          `db:"category_name"           json:"category_name"`
	UnitAbbr              string          `db:"unit_abbr"               json:"unit_abbr"`
	UnitAllowDecimal      bool            `db:"unit_allow_decimal"      json:"unit_allow_decimal"`
	StockQty              decimal.Decimal `db:"stock_qty"               json:"stock_qty"`
	CreatedByName         *string         `db:"created_by_name"         json:"created_by_name,omitempty"`
	PreferredSupplierName *string         `db:"preferred_supplier_name" json:"preferred_supplier_name,omitempty"`
	// The rule supplier (SUP-12): only when there's no own supplier, from a plugin's
	// rule (FillRuleSuppliers). Never stored; read sites opt in.
	RuleSupplierID   *int64 `db:"-" json:"-"`
	RuleSupplierName string `db:"-" json:"-"`
	RuleSupplierWhy  string `db:"-" json:"-"`
	// Barcodes are the extra codes (product_barcodes), oldest first; Barcode is the main one.
	Barcodes pq.StringArray `db:"barcodes" json:"barcodes"`
	// TillPack names pack sizes a cashier set at the till ("Card ×28"); review list only.
	TillPack *string `db:"till_pack" json:"-"`
	// ReviewNotes are plugins' reasons it is on Items to review (REV-1); review list only.
	ReviewNotes []ReviewNote `db:"-" json:"review_notes,omitempty"`
	// Plugin-contributed, not persisted: till-card badge pins (e.g. quality tier).
	Badges   []string `db:"-" json:"badges,omitempty"`
	TillLine string   `db:"-" json:"tillLine,omitempty"`
	// Plugin-contributed, not persisted: an optional till line-discount suggestion
	// (e.g. a plugin markdown) the cashier is prompted to apply.
	Suggestion *SaleSuggestion `db:"-" json:"suggestion,omitempty"`
}

// IsLowStock reports whether on-hand quantity is at or below the reorder level.
func (p Product) IsLowStock() bool {
	// A frozen product's count is only the back (the front shelf isn't counted).
	return !p.StockFrozen && p.StockQty.LessThanOrEqual(decimal.NewFromInt(int64(p.ReorderLevel)))
}

type CreateInput struct {
	Name           string  `json:"name"            form:"name"            validate:"required,min=1,max=150"`
	NameLocal      *string `json:"name_local"      form:"name_local"`
	Barcode        *string `json:"barcode"         form:"barcode"         validate:"omitempty,max=50"`
	CategoryID     int64   `json:"category_id"     form:"category_id"     validate:"required,gt=0"`
	UnitID         int64   `json:"unit_id"         form:"unit_id"         validate:"required,gt=0"`
	CostPrice      string  `json:"cost_price"      form:"cost_price"`
	SellingPrice   string  `json:"selling_price"   form:"selling_price"`
	WholesalePrice string  `json:"wholesale_price" form:"wholesale_price"`
	TaxRate        string  `json:"tax_rate"        form:"tax_rate"`
	ReorderLevel   int     `json:"reorder_level"   form:"reorder_level"   validate:"gte=0"`
	// ReorderAuto nil = a new product starts Auto, an update keeps the mode.
	// ReorderStart moves an Auto product's starting guess (nil = keep); on an Auto
	// product ReorderLevel is not written (the nightly run owns it).
	ReorderAuto    *bool `json:"reorder_auto"  form:"-"`
	ReorderStart   *int  `json:"reorder_start" form:"-" validate:"omitempty,gte=0"`
	TrackSerial    bool  `json:"track_serial"    form:"track_serial"`
	WarrantyMonths int   `json:"warranty_months" form:"warranty_months" validate:"gte=0,lte=600"`
	// IsService marks a non-stocked service line. Not on the normal admin form
	// (defaults false); set by plugins via the products service.
	IsService bool `json:"is_service" form:"is_service"`
	// PreferredSupplierID is an optional default supplier (nil/0 = none). The form
	// posts an empty string for "none"; bind to *int64 so 0 stays nil.
	PreferredSupplierID *int64 `json:"preferred_supplier_id" form:"preferred_supplier_id"`
	// RepriceStock applies a changed selling price to the stock already on the
	// shelf, by clearing the per-lot prices so those lots follow the product
	// again. Only meaningful on update; a new product has no lots yet.
	RepriceStock bool `json:"reprice_stock" form:"reprice_stock"`
	// Ingredient makes a new product counted in storage and never offered to sell
	// (frozen + not for sale, SALE-57) — a kitchen ingredient made in one step. Insert only.
	Ingredient bool `json:"-" form:"-"`
	// NotForSale makes a new stocked product start not for sale (the product form's
	// shop default, FORM-2); a service ignores it. Insert only.
	NotForSale bool `json:"-" form:"-"`
	// PictureURL: nil = keep (an app that doesn't know pictures), "" = none, else an
	// uploads/products address (checked at the API, PIC-1).
	PictureURL *string `json:"-" form:"-"`
}

type UpdateInput = CreateInput

type ListQuery struct {
	Page       int    `query:"page"        form:"page"`
	Limit      int    `query:"limit"       form:"limit"`
	CategoryID *int64 `query:"category_id" form:"category_id"`
	Search     string `query:"search"      form:"search"`
	LowStock   bool   `query:"low_stock"   form:"low_stock"`
	// PreferredSupplierID filters to products whose preferred (default) supplier is
	// this one — used by the reorder picker to build a per-supplier order. nil = all.
	PreferredSupplierID *int64 `query:"supplier_id" form:"supplier_id"`
	// IncludeServices lets a caller see non-stocked service lines, which every
	// other list deliberately hides (stock, valuation and low-stock columns are
	// meaningless for them). Needed by pickers that attach a service to
	// something — a cashier menu card, for instance — otherwise a service can be
	// created but never put in front of a cashier.
	IncludeServices bool `query:"include_services" form:"include_services"`
	// IncludeInactive shows disabled products too (the admin "Show disabled"
	// toggle). Off by default, so every existing caller keeps seeing active only.
	IncludeInactive bool `query:"include_inactive" form:"include_inactive"`
	// Fuzzy enables typo-tolerant matching. Not a query param: the service sets
	// it only for the rescue pass after a strict search came back empty.
	Fuzzy bool `query:"-" form:"-"`
	// AlsoIDs widens LowStock to "low, or one of these" (a plugin pulling whole
	// groups into the reorder list). The other filters still apply.
	AlsoIDs []int64 `query:"-" form:"-"`
	// NotDerived leaves out products made from another (an active conversion's
	// target: loose rice from a bag) — the original is what gets reordered.
	NotDerived bool `query:"-" form:"-"`
	// FixedLearned: only Fixed products the nightly run has numbers for (the
	// "levels look off" list, which the caller narrows further).
	FixedLearned bool `query:"-" form:"-"`
}

// MaxListLimit is the largest page List will serve. Callers that need the whole
// catalog must use ListAll — List is for paging, not for bulk reads.
const MaxListLimit = 100

// Normalize applies sane pagination defaults/bounds.
//
// Over-asking clamps DOWN TO THE MAXIMUM, never to something smaller. The old
// rule was "> 100 → 50", so a caller asking for 10000 silently got 50 — fewer
// than the cap it exceeded. That turned every bulk read into a quiet 50-row
// truncation, and any total summed from those rows was wrong (the Inventory
// Valuation report reported 14% of real stock value this way).
func (q *ListQuery) Normalize() {
	if q.Page < 1 {
		q.Page = 1
	}
	switch {
	case q.Limit < 1:
		q.Limit = 50
	case q.Limit > MaxListLimit:
		q.Limit = MaxListLimit
	}
}

func (q ListQuery) offset() int { return (q.Page - 1) * q.Limit }

// --- repository ---

const selectProduct = `
	SELECT p.*, c.name AS category_name, u.abbreviation AS unit_abbr,
	       u.allow_decimal AS unit_allow_decimal,
	       COALESCE(s.quantity, 0) AS stock_qty,
	       psup.name AS preferred_supplier_name,
	       ARRAY(SELECT pb.barcode FROM product_barcodes pb WHERE pb.product_id = p.id AND pb.pack_id IS NULL ORDER BY pb.id) AS barcodes,
	       (SELECT f.name FROM product_families f WHERE f.id = p.family_id) AS family_name,
	       ARRAY(SELECT fv.value FROM product_variant_values v JOIN family_levels l ON l.id = v.level_id
	             JOIN family_values fv ON fv.id = v.value_id WHERE v.product_id = p.id ORDER BY l.position) AS variant_values
	FROM products p
	JOIN categories c ON c.id = p.category_id
	JOIN units u      ON u.id = p.unit_id
	LEFT JOIN stock s ON s.product_id = p.id
	LEFT JOIN suppliers psup ON psup.id = p.preferred_supplier_id`

type Repository struct{ db db.Queryer }

func NewRepository(q db.Queryer) *Repository { return &Repository{db: q} }

// searchMatchIDs returns the plugin-contributed ids for a query (empty when no
// contributor is set, no search term, or the contributor errors — it must never
// break the core search).
func searchMatchIDs(ctx context.Context, q ListQuery) []int64 {
	if q.Search == "" || SearchContributor == nil {
		return nil
	}
	ids, err := SearchContributor(ctx, q.Search)
	if err != nil {
		return nil
	}
	return ids
}

// subcatsCTE expands a selected category to itself + all descendants so that
// filtering by a parent category also returns products in its sub-categories.
// $4 is the category id; the search placeholders occupy $1-$3 (see searchClause).
const subcatsCTE = `
	WITH RECURSIVE subcats AS (
		SELECT id FROM categories WHERE $4::bigint IS NOT NULL AND id = $4
		UNION ALL
		SELECT c.id FROM categories c JOIN subcats sc ON c.parent_id = sc.id
	)`

// searchArgs binds the three searchClause placeholders for a query.
func (q ListQuery) searchArgs() (any, any, bool) {
	toks := searchTokens(q.Search)
	if len(toks) == 0 {
		return nil, nil, false
	}
	return pq.Array(toks), q.Search, q.Fuzzy
}

func (r *Repository) List(ctx context.Context, q ListQuery) ([]Product, error) {
	toks, raw, fuzzy := q.searchArgs()
	var rows []Product
	byRule, err := ruleProductIDs(ctx, r.db, q.PreferredSupplierID)
	if err != nil {
		return nil, err
	}
	err = r.db.SelectContext(ctx, &rows, subcatsCTE+selectProduct+`
		WHERE (p.is_active = true OR $9) AND p.merged_into_id IS NULL AND (p.is_service = false OR $8)
		  AND (`+searchClause+` OR p.id = ANY($11::bigint[]))
		  AND ($4::bigint IS NULL OR p.category_id IN (SELECT id FROM subcats))
		  AND ($5 = false OR NOT p.stock_frozen AND (COALESCE(s.quantity,0) <= p.reorder_level OR p.id = ANY($12::bigint[])))
		  AND ($10::bigint IS NULL OR p.preferred_supplier_id = $10 OR (p.preferred_supplier_id IS NULL AND p.id = ANY($15::bigint[])))
		  AND ($13 = false OR NOT EXISTS (SELECT 1 FROM product_conversions pc WHERE pc.to_product_id = p.id AND pc.is_active))
		  AND ($14 = false OR (NOT p.reorder_auto AND p.reorder_calc IS NOT NULL))
		ORDER BY `+searchRank+` p.name, p.id
		LIMIT $6 OFFSET $7`,
		toks, raw, fuzzy, q.CategoryID, q.LowStock, q.Limit, q.offset(), q.IncludeServices, q.IncludeInactive, q.PreferredSupplierID,
		pq.Array(searchMatchIDs(ctx, q)), pq.Array(q.AlsoIDs), q.NotDerived, q.FixedLearned, pq.Array(byRule))
	return rows, err
}

// Sellable is every active product (services too), by name — a till's whole
// catalogue for a client that sells from a copy.
func (r *Repository) Sellable(ctx context.Context) ([]Product, error) {
	var rows []Product
	err := r.db.SelectContext(ctx, &rows, selectProduct+`
		WHERE p.is_active AND p.merged_into_id IS NULL ORDER BY p.name, p.id`)
	return rows, err
}

// FrequentProducts backs the till's dynamic "Frequently sold" shortcut grid on
// the top menu: full product cards ranked by net quantity sold (after returns)
// since `since`. It excludes services, pass-through products (reload face value
// can't be tap-added), disabled products, and anything currently out of stock —
// so the grid only ever offers real, sellable stock a cashier can tap.
func (r *Repository) FrequentProducts(ctx context.Context, since time.Time, limit int) ([]Product, error) {
	var ids []int64
	if err := r.db.SelectContext(ctx, &ids, `
		SELECT si.product_id
		FROM sale_items si
		JOIN sales s    ON s.id = si.sale_id
		JOIN products p ON p.id = si.product_id
		LEFT JOIN stock st ON st.product_id = p.id
		WHERE s.status <> 'void' AND s.created_at >= $1
		  AND p.is_active AND NOT p.is_service AND NOT p.pass_through
		  AND (COALESCE(st.quantity, 0) > 0 OR p.stock_frozen)
		GROUP BY si.product_id
		HAVING SUM(si.quantity - si.returned_qty) > 0
		ORDER BY SUM(si.quantity - si.returned_qty) DESC, MAX(s.created_at) DESC
		LIMIT $2`, since, limit); err != nil {
		return nil, err
	}
	return r.byIDsOrdered(ctx, ids)
}

// byIDsOrdered loads full product cards for the given ids and returns them in the
// same order as `ids` (a single SELECT ... = ANY, re-sorted in Go — Postgres does
// not preserve IN-list order).
func (r *Repository) byIDsOrdered(ctx context.Context, ids []int64) ([]Product, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []Product
	if err := r.db.SelectContext(ctx, &rows, selectProduct+` WHERE p.id = ANY($1)`, pq.Array(ids)); err != nil {
		return nil, err
	}
	byID := make(map[int64]Product, len(rows))
	for _, p := range rows {
		byID[p.ID] = p
	}
	out := make([]Product, 0, len(ids))
	for _, id := range ids {
		if p, ok := byID[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

// barcodeIs is true when product p carries the code in $n, as its main barcode
// or one of its extras. Every barcode lookup goes through it.
func barcodeIs(n string) string {
	return `(p.barcode = ` + n + ` OR EXISTS (SELECT 1 FROM product_barcodes pb WHERE pb.product_id = p.id AND pb.barcode = ` + n + `))`
}

// searchRank puts the most likely hit first when the user is searching: an exact
// barcode, then names that START with what was typed (so "pen" leads with "Pen
// Box", not "Atlas Chooty Blue Pen"), then everything else alphabetically. With
// no search term every product ranks 3 and the order collapses to plain by-name.
var searchRank = `
	CASE
		WHEN $2::text IS NOT NULL AND ` + barcodeIs("$2") + ` THEN 0
		WHEN $2::text IS NOT NULL AND lower(p.name) LIKE lower($2) || '%' THEN 1
		WHEN $2::text IS NOT NULL AND lower(p.name) LIKE '%' || lower($2) || '%' THEN 2
		ELSE 3
	END,`

// ListAll returns every non-service product (active only unless
// includeDisabled) with no pagination, for spreadsheet export where the whole
// catalog must round-trip (the paginated List clamps Limit to 100, so it can
// never stream more than one page).
func (r *Repository) ListAll(ctx context.Context, includeDisabled bool) ([]Product, error) {
	var rows []Product
	err := r.db.SelectContext(ctx, &rows, selectProduct+`
		WHERE (p.is_active = true OR $1) AND p.merged_into_id IS NULL AND p.is_service = false
		ORDER BY p.name, p.id`, includeDisabled)
	return rows, err
}

func (r *Repository) FindByID(ctx context.Context, id int64) (*Product, error) {
	var p Product
	err := r.db.GetContext(ctx, &p, selectProduct+` WHERE p.id = $1`, id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) FindByBarcode(ctx context.Context, barcode string) (*Product, error) {
	var p Product
	err := r.db.GetContext(ctx, &p,
		selectProduct+` WHERE `+barcodeIs("$1")+` AND p.is_active = true`, barcode)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// FindByName matches an active product by case-insensitive name. Used by the
// catalog import to make the export→edit→re-upload round-trip idempotent for
// barcode-less products (which can't be matched on barcode). When several share
// a name it returns the oldest, so repeated imports converge on one row.
func (r *Repository) FindByName(ctx context.Context, name string) (*Product, error) {
	var p Product
	err := r.db.GetContext(ctx, &p,
		selectProduct+` WHERE LOWER(p.name) = LOWER($1) AND p.is_active = true ORDER BY p.id LIMIT 1`, name)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// BarcodeExists reports whether any product (active or not) already carries this
// barcode, main or extra, so a generated code never shadows an existing or deactivated product.
func (r *Repository) BarcodeExists(ctx context.Context, code string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists,
		`SELECT EXISTS(SELECT 1 FROM products WHERE barcode = $1)
		   OR EXISTS(SELECT 1 FROM product_barcodes WHERE barcode = $1)`, code)
	return exists, err
}

// ListServices returns active service products. Services are few by nature
// (a print counter, a coffee, a top-up line), so this is an unpaged list
// meant for pickers that attribute something to a service.
// AllServices is every service product, disabled ones last, for the admin list
// (where a disabled service must stay reachable to be enabled again).
func (r *Repository) AllServices(ctx context.Context) ([]Product, error) {
	var rows []Product
	err := r.db.SelectContext(ctx, &rows, selectProduct+`
		WHERE p.is_service AND p.merged_into_id IS NULL
		ORDER BY p.is_active DESC, p.name`)
	return rows, err
}

func (r *Repository) ListServices(ctx context.Context) ([]Product, error) {
	var rows []Product
	err := r.db.SelectContext(ctx, &rows, selectProduct+`
		WHERE p.is_service AND p.is_active
		ORDER BY p.name`)
	return rows, err
}

// TouchBarcode stamps when a code was last scanned (till, intake), on the extra
// that carries it or on the product whose main barcode it is. Unknown codes are a
// no-op.
func (r *Repository) TouchBarcode(ctx context.Context, code string) error {
	if _, err := r.db.ExecContext(ctx, `UPDATE product_barcodes SET last_scanned_at = now() WHERE barcode = $1`, code); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `UPDATE products SET barcode_scanned_at = now() WHERE barcode = $1`, code)
	return err
}
