package families

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"karots-suite/internal/apperr"
	appdb "karots-suite/internal/db"
	"karots-suite/internal/features/products"
	"karots-suite/internal/features/stock"
)

// Create makes the family, its levels and values, and one product per
// combination (VAR-1). All in one save (VAR-23).
func (s *Service) Create(ctx context.Context, in Input) (int64, error) {
	r, err := in.check()
	if err != nil {
		return 0, err
	}
	if len(in.Levels) == 0 {
		return 0, apperr.Validation("a family needs at least one level")
	}
	var id int64
	err = appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		if id, err = insertFamily(ctx, tx, r, in); err != nil {
			return err
		}
		return s.sync(ctx, tx, id)
	})
	return id, err
}

// insertFamily writes the family row and its levels and values (no products yet).
func insertFamily(ctx context.Context, tx *sqlx.Tx, r row, in Input) (int64, error) {
	var id int64
	if err := tx.GetContext(ctx, &id, `
		INSERT INTO product_families (name, category_id, unit_id, tax_rate, preferred_supplier_id, has_expiry,
		  track_serial, warranty_months, picture_url, selling_price, wholesale_price, cost_price, barcode)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id`,
		r.name, in.CategoryID, in.UnitID, r.tax, in.SupplierID, in.HasExpiry, in.TrackSerial,
		in.WarrantyMonths, in.Picture, r.selling, r.whole, r.cost, r.barcode); err != nil {
		return 0, dupBarcode(err)
	}
	var prev []int64 // the level above's value ids
	for i, l := range in.Levels {
		ids, err := insertLevel(ctx, tx, id, i+1, l, prev)
		if err != nil {
			return 0, err
		}
		prev = ids
	}
	return id, nil
}

// insertLevel writes one level of a new family: its shared values, and each
// parent's own values (a parent named by text one level up: every value there
// with that text gets them). It returns every value id it wrote.
func insertLevel(ctx context.Context, tx *sqlx.Tx, family int64, pos int, l LevelInput, prev []int64) ([]int64, error) {
	name := l.Name
	if name == "" {
		return nil, apperr.Validation("every level needs a name")
	}
	shared, sharedP, err := pricedValues(name, l.Values, l.Prices, l.Whole, l.Costs)
	if err != nil {
		return nil, err
	}
	var level int64
	if err := tx.GetContext(ctx, &level, `INSERT INTO family_levels (family_id, position, name) VALUES ($1, $2, $3) RETURNING id`,
		family, pos, name); err != nil {
		return nil, err
	}
	var all []int64
	add := func(parent *int64, vals []string, p valuePrices) error {
		for i, v := range vals {
			var vid int64
			if err := tx.GetContext(ctx, &vid, `INSERT INTO family_values (level_id, parent_value_id, position, value, selling_price, wholesale_price, cost_price)
				VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`, level, parent, i+1, v, p.sell[i], p.whole[i], p.cost[i]); err != nil {
				return err
			}
			all = append(all, vid)
		}
		return nil
	}
	if err := add(nil, shared, sharedP); err != nil {
		return nil, err
	}
	sharedIDs := append([]int64{}, all...)
	for _, o := range l.Own {
		vals, prices, err := pricedValues(name, o.Values, o.Prices, o.Whole, o.Costs)
		if err != nil {
			return nil, err
		}
		var parents []int64
		if err := tx.SelectContext(ctx, &parents, `SELECT id FROM family_values WHERE id = ANY($1) AND lower(btrim(value)) = lower(btrim($2))`,
			pq.Array(prev), o.Parent); err != nil {
			return nil, err
		}
		if len(parents) == 0 {
			return nil, apperr.Validation(name + ": there is no " + o.Parent + " one level up")
		}
		for _, p := range parents {
			if err := add(&p, vals, prices); err != nil {
				return nil, err
			}
			for _, sk := range o.Skip {
				res, err := tx.ExecContext(ctx, `INSERT INTO family_value_skips (parent_value_id, value_id)
					SELECT $1, id FROM family_values WHERE id = ANY($2) AND lower(btrim(value)) = lower(btrim($3)) ON CONFLICT DO NOTHING`, p, pq.Array(sharedIDs), sk)
				if err != nil {
					return nil, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					return nil, apperr.Validation(name + ": " + o.Parent + " leaves out " + sk + ", which isn't a value here")
				}
			}
		}
	}
	return all, nil
}

// Update saves the family's own fields; the database carries them to every
// variant (00050: shared fields, names, followed prices and picture).
func (s *Service) Update(ctx context.Context, id int64, in Input) error {
	r, err := in.check()
	if err != nil {
		return err
	}
	return appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		var ids []int64
		if err := tx.SelectContext(ctx, &ids, `SELECT id FROM products WHERE family_id = $1`, id); err != nil {
			return err
		}
		for _, p := range ids {
			if err := products.UnitFits(ctx, tx, p, in.UnitID); err != nil {
				return err
			}
		}
		res, err := tx.ExecContext(ctx, `
			UPDATE product_families SET name = $2, category_id = $3, unit_id = $4, tax_rate = $5, preferred_supplier_id = $6,
			  has_expiry = $7, track_serial = $8, warranty_months = $9, picture_url = $10, selling_price = $11,
			  wholesale_price = $12, cost_price = $13, barcode = $14
			WHERE id = $1`,
			id, r.name, in.CategoryID, in.UnitID, r.tax, in.SupplierID, in.HasExpiry, in.TrackSerial,
			in.WarrantyMonths, in.Picture, r.selling, r.whole, r.cost, r.barcode)
		if err != nil {
			return dupBarcode(err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return apperr.NotFound("family")
		}
		if in.RepriceStock {
			var followers []int64
			if err := tx.SelectContext(ctx, &followers, `SELECT id FROM products WHERE family_id = $1 AND NOT own_price`, id); err != nil {
				return err
			}
			for _, p := range followers {
				if err := stock.NewRepository(tx).ClearBatchPrices(ctx, p); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// sync makes the family's products match its levels: a product for every new
// combination, and a variant whose combination is gone released (VAR-13), then
// every variant re-named and re-priced from the family.
func (s *Service) sync(ctx context.Context, tx *sqlx.Tx, id int64) error {
	f, err := load(ctx, tx, id)
	if err != nil {
		return err
	}
	combos := Expand(f.Levels)
	if len(combos) == 0 {
		return apperr.Validation("every level needs at least one value")
	}
	if len(combos) > MaxVariants {
		return apperr.Validation("that would make more than 500 variants")
	}
	have := map[string]bool{}
	want := map[string]bool{}
	for _, c := range combos {
		want[c.Key()] = true
	}
	for _, v := range f.Variants {
		k := Combo(valuesOf(v.ValueIDs)).Key()
		if !want[k] || have[k] {
			if err := release(ctx, tx, v.ProductID, false); err != nil {
				return err
			}
			continue
		}
		have[k] = true
	}
	for _, c := range combos {
		if have[c.Key()] {
			continue
		}
		if err := s.makeVariant(ctx, tx, f, c); err != nil {
			return err
		}
	}
	return touch(ctx, tx, id)
}

func (s *Service) makeVariant(ctx context.Context, tx *sqlx.Tx, f *Family, c Combo) error {
	pic := f.Picture
	cost := f.Cost // its last costed value's, else the family's (VAR-6)
	for _, v := range c {
		if v.Cost != nil {
			cost = *v.Cost
		}
	}
	pid, err := products.CreateTx(ctx, tx, products.CreateInput{
		Name: VariantName(f.Name, c), CategoryID: f.CategoryID, UnitID: f.UnitID,
		CostPrice: cost.String(), SellingPrice: f.Selling.String(), WholesalePrice: f.Wholesale.String(),
		TaxRate: f.TaxRate.String(), TrackSerial: f.TrackSerial, WarrantyMonths: f.WarrantyMonths,
		PreferredSupplierID: f.SupplierID, PictureURL: &pic,
	})
	if err != nil {
		return err
	}
	for i, v := range c {
		if _, err := tx.ExecContext(ctx, `INSERT INTO product_variant_values (product_id, level_id, value_id) VALUES ($1, $2, $3)`,
			pid, f.Levels[i].ID, v.ID); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE products SET family_id = $2 WHERE id = $1`, pid, f.ID)
	return err
}

// touch re-runs the follow trigger on every variant (names after a value or
// level change).
func touch(ctx context.Context, tx *sqlx.Tx, id int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE product_families SET name = name WHERE id = $1`, id)
	if err == nil {
		_, err = tx.ExecContext(ctx, `UPDATE products SET family_id = family_id WHERE family_id = $1`, id)
	}
	return err
}

// release takes a product out of its family (VAR-13, 15): it keeps its name,
// price (now its own) and history. Turned off as well when asked and it has no
// stock and no history (a value removed before anything happened to it).
func release(ctx context.Context, tx *sqlx.Tx, pid int64, keepOn bool) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM product_variant_values WHERE product_id = $1`, pid); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		UPDATE products SET family_id = NULL, own_price = false, own_picture = false,
		  is_active = is_active AND ($2 OR EXISTS (SELECT 1 FROM stock_movements WHERE product_id = $1)
		     OR EXISTS (SELECT 1 FROM sale_items WHERE product_id = $1)
		     OR EXISTS (SELECT 1 FROM purchase_items WHERE product_id = $1)
		     OR EXISTS (SELECT 1 FROM stock WHERE product_id = $1 AND quantity <> 0))
		WHERE id = $1`, pid, keepOn)
	return err
}

// Leave takes a variant out of its family; it stays a normal product (VAR-15).
func (s *Service) Leave(ctx context.Context, productID int64) error {
	return appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		var fam sql.NullInt64
		if err := tx.GetContext(ctx, &fam, `SELECT family_id FROM products WHERE id = $1`, productID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperr.NotFound("product")
			}
			return err
		}
		if !fam.Valid {
			return apperr.Validation("it isn't in a family")
		}
		return release(ctx, tx, productID, true)
	})
}

func valuesOf(ids []int64) []Value {
	out := make([]Value, len(ids))
	for i, id := range ids {
		out[i] = Value{ID: id}
	}
	return out
}

// SetOwn switches a variant's own price / own picture (nil = leave it). Off puts
// it back on the family's (the follow trigger, VAR-5/7).
func (s *Service) SetOwn(ctx context.Context, productID int64, price, picture *bool) error {
	res, err := s.db.ExecContext(ctx, `UPDATE products SET own_price = COALESCE($2, own_price), own_picture = COALESCE($3, own_picture)
		WHERE id = $1 AND family_id IS NOT NULL`, productID, price, picture)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.Validation("it isn't in a family")
	}
	return nil
}
