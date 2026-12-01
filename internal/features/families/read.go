package families

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"

	"karots-suite/internal/apperr"
)

// Get is the family with its levels, values and variants (turned-off ones too).
func (s *Service) Get(ctx context.Context, id int64) (*Family, error) {
	return load(ctx, s.db, id)
}

func load(ctx context.Context, q sqlx.QueryerContext, id int64) (*Family, error) {
	var f Family
	if err := sqlx.GetContext(ctx, q, &f, `
		SELECT id, name, category_id, unit_id, tax_rate, preferred_supplier_id, has_expiry, track_serial,
		       warranty_months, picture_url, selling_price, wholesale_price, cost_price, barcode
		FROM product_families WHERE id = $1`, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperr.NotFound("family")
		}
		return nil, err
	}
	if err := sqlx.SelectContext(ctx, q, &f.Levels, `SELECT id, name, position FROM family_levels WHERE family_id = $1 ORDER BY position`, id); err != nil {
		return nil, err
	}
	var vals []struct {
		Value
		Level int64 `db:"level_id"`
	}
	if err := sqlx.SelectContext(ctx, q, &vals, `
		SELECT v.id, COALESCE(v.parent_value_id, 0) AS parent, v.value AS text, v.position, v.selling_price, v.wholesale_price, v.cost_price, v.level_id
		FROM family_values v JOIN family_levels l ON l.id = v.level_id
		WHERE l.family_id = $1 ORDER BY v.position, v.id`, id); err != nil {
		return nil, err
	}
	at := map[int64]int{}
	for i, l := range f.Levels {
		at[l.ID] = i
	}
	for _, v := range vals {
		f.Levels[at[v.Level]].Values = append(f.Levels[at[v.Level]].Values, v.Value)
	}
	var skips []struct {
		Skip
		Level int64 `db:"level_id"`
	}
	if err := sqlx.SelectContext(ctx, q, &skips, `
		SELECT k.parent_value_id, k.value_id, v.level_id
		FROM family_value_skips k JOIN family_values v ON v.id = k.value_id JOIN family_levels l ON l.id = v.level_id
		WHERE l.family_id = $1 ORDER BY k.parent_value_id, v.position`, id); err != nil {
		return nil, err
	}
	for _, k := range skips {
		f.Levels[at[k.Level]].Skips = append(f.Levels[at[k.Level]].Skips, k.Skip)
	}
	if err := sqlx.SelectContext(ctx, q, &f.Variants, `
		SELECT p.id, p.name, p.barcode, p.selling_price, p.wholesale_price, p.cost_price, p.own_price, p.own_picture,
		       p.picture_url, p.is_active, COALESCE(st.quantity, 0) AS stock
		FROM products p LEFT JOIN stock st ON st.product_id = p.id
		WHERE p.family_id = $1 ORDER BY p.id`, id); err != nil {
		return nil, err
	}
	var pv []struct {
		Product int64  `db:"product_id"`
		Value   int64  `db:"value_id"`
		Text    string `db:"value"`
	}
	if err := sqlx.SelectContext(ctx, q, &pv, `
		SELECT v.product_id, v.value_id, fv.value
		FROM product_variant_values v JOIN family_levels l ON l.id = v.level_id JOIN family_values fv ON fv.id = v.value_id
		WHERE l.family_id = $1 ORDER BY v.product_id, l.position`, id); err != nil {
		return nil, err
	}
	idx := map[int64]int{}
	for i, v := range f.Variants {
		idx[v.ProductID] = i
	}
	for _, r := range pv {
		if i, ok := idx[r.Product]; ok {
			f.Variants[i].ValueIDs = append(f.Variants[i].ValueIDs, r.Value)
			f.Variants[i].Values = append(f.Variants[i].Values, r.Text)
		}
	}
	return &f, nil
}

// Summary is one family in a list.
type Summary struct {
	ID       int64           `db:"id"`
	Name     string          `db:"name"`
	Variants int             `db:"variants"`
	Stock    decimal.Decimal `db:"stock"`
}

// List is every family with its live variants and their stock, by name.
func (s *Service) List(ctx context.Context) ([]Summary, error) {
	out := []Summary{}
	err := s.db.SelectContext(ctx, &out, `
		SELECT f.id, f.name, COUNT(p.id) FILTER (WHERE p.is_active) AS variants, COALESCE(SUM(st.quantity), 0) AS stock
		FROM product_families f
		LEFT JOIN products p ON p.family_id = f.id
		LEFT JOIN stock st ON st.product_id = p.id
		GROUP BY f.id ORDER BY lower(f.name), f.id`)
	return out, err
}

// Tile is what a family's till card shows (VAR-18): its name, price and picture,
// and the stock of its live variants.
type Tile struct {
	ID      int64           `db:"id"`
	Name    string          `db:"name"`
	Selling decimal.Decimal `db:"selling_price"`
	Whole   decimal.Decimal `db:"wholesale_price"`
	Picture string          `db:"picture_url"`
	Stock   decimal.Decimal `db:"stock"`
	Barcode *string         `db:"barcode"`
}

// Tiles reads the cards of these families.
func (s *Service) Tiles(ctx context.Context, ids []int64) (map[int64]Tile, error) {
	var rows []Tile
	if err := s.db.SelectContext(ctx, &rows, `
		SELECT f.id, f.name, f.selling_price, f.wholesale_price, f.picture_url, f.barcode,
		       COALESCE((SELECT SUM(st.quantity) FROM products p JOIN stock st ON st.product_id = p.id
		                 WHERE p.family_id = f.id AND p.is_active), 0) AS stock
		FROM product_families f WHERE f.id = ANY($1)`, pq.Array(ids)); err != nil {
		return nil, err
	}
	out := make(map[int64]Tile, len(rows))
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, nil
}

// ByBarcode is the family a code belongs to (VAR-9), 0 when none.
func (s *Service) ByBarcode(ctx context.Context, code string) (int64, error) {
	var id int64
	err := s.db.GetContext(ctx, &id, `SELECT id FROM product_families WHERE barcode = $1`, code)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// LevelNames is each family's level names in order (a products sheet's Options).
func (s *Service) LevelNames(ctx context.Context, ids []int64) (map[int64][]string, error) {
	var rows []struct {
		Family int64  `db:"family_id"`
		Name   string `db:"name"`
	}
	if err := s.db.SelectContext(ctx, &rows, `SELECT family_id, name FROM family_levels WHERE family_id = ANY($1) ORDER BY family_id, position`, pq.Array(ids)); err != nil {
		return nil, err
	}
	out := map[int64][]string{}
	for _, r := range rows {
		out[r.Family] = append(out[r.Family], r.Name)
	}
	return out, nil
}

// Ref names a product's family.
type Ref struct {
	ID   int64  `db:"family_id"`
	Name string `db:"name"`
}

// Of is the family of each of these products that has one (lists fold by it, VAR-20).
func (s *Service) Of(ctx context.Context, productIDs []int64) (map[int64]Ref, error) {
	var rows []struct {
		Ref
		Product int64 `db:"id"`
	}
	if err := s.db.SelectContext(ctx, &rows, `
		SELECT p.id, p.family_id, f.name FROM products p JOIN product_families f ON f.id = p.family_id
		WHERE p.id = ANY($1)`, pq.Array(productIDs)); err != nil {
		return nil, err
	}
	out := make(map[int64]Ref, len(rows))
	for _, r := range rows {
		out[r.Product] = r.Ref
	}
	return out, nil
}
