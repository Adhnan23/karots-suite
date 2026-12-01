package ledgercheck_test

import (
	"context"
	"slices"
	"testing"

	"github.com/jmoiron/sqlx"

	"karots-suite/internal/ledgercheck/ltest"
)

// A small family breaks no rule; each corruption below breaks the rule it names.
//
//	Case: Model S21 | iPhone; Colour shared Black, Blue; iPhone's own: Gold.
//	Variants: Case S21 Black (p1, barcode B1), Case S21 Blue (p2), Case iPhone Gold (p3).
func TestVariantRules(t *testing.T) {
	ctx := context.Background()
	conn := ltest.NewDB(t)
	ids := makeFamily(t, ctx, conn) // $1 p1 $2 p2 $3 p3 $4 family $5 colour level $6 Black $7 Gold $8 Blue

	if vs := run(t, ctx, conn); len(vs) != 0 {
		t.Fatalf("clean family broke rules: %+v", vs)
	}
	// The follow triggers (00050) would mend a corrupted variant before the auditor saw it.
	exec(t, ctx, conn, `ALTER TABLE products DISABLE TRIGGER products_family_follow; ALTER TABLE products DISABLE TRIGGER products_family_shared`)
	cases := []struct{ rule, breakIt, mend string }{
		{"VAR-1", `DELETE FROM product_variant_values WHERE product_id = $1 AND level_id = $5`,
			`INSERT INTO product_variant_values (product_id, level_id, value_id) VALUES ($1, $5, $6)`},
		{"VAR-1", `UPDATE product_variant_values SET value_id = $6 WHERE product_id = $2 AND level_id = $5`,
			`UPDATE product_variant_values SET value_id = $8 WHERE product_id = $2 AND level_id = $5`},
		{"VAR-2", `UPDATE product_variant_values SET value_id = $6 WHERE product_id = $3 AND level_id = $5`,
			`UPDATE product_variant_values SET value_id = $7 WHERE product_id = $3 AND level_id = $5`},
		{"VAR-3", `UPDATE products SET name = 'Case S21 black' WHERE id = $1`,
			`UPDATE products SET name = 'Case S21 Black' WHERE id = $1`},
		{"VAR-4", `UPDATE products SET tax_rate = 5 WHERE id = $1`, `UPDATE products SET tax_rate = 0 WHERE id = $1`},
		{"VAR-4", `UPDATE products SET picture_url = '/uploads/products/x.jpg' WHERE id = $1`,
			`UPDATE products SET picture_url = '' WHERE id = $1`},
		{"VAR-5", `UPDATE products SET selling_price = 1501 WHERE id = $1`,
			`UPDATE products SET selling_price = 1500 WHERE id = $1`},
		{"VAR-5", `UPDATE family_values SET selling_price = 1700 WHERE id = $6`,
			`UPDATE family_values SET selling_price = NULL WHERE id = $6`},
		{"VAR-5", `UPDATE family_values SET wholesale_price = 1300 WHERE id = $6`,
			`UPDATE family_values SET wholesale_price = NULL WHERE id = $6`},
		{"VAR-9", `ALTER TABLE product_families DISABLE TRIGGER product_families_barcode_one_owner; UPDATE product_families SET barcode = 'B1' WHERE id = $4; ALTER TABLE product_families ENABLE TRIGGER product_families_barcode_one_owner`,
			`UPDATE product_families SET barcode = NULL WHERE id = $4`},
	}
	for _, c := range cases {
		exec(t, ctx, conn, c.breakIt, ids...)
		got := rules(run(t, ctx, conn))
		exec(t, ctx, conn, c.mend, ids...)
		if !slices.Contains(got, c.rule) {
			t.Errorf("%s: corruption not seen (got %v)", c.rule, got)
		}
	}
	exec(t, ctx, conn, `ALTER TABLE products ENABLE TRIGGER products_family_follow; ALTER TABLE products ENABLE TRIGGER products_family_shared`)
	// An own price or own picture is the variant's to keep.
	exec(t, ctx, conn, `UPDATE products SET own_price = true, selling_price = 1700, own_picture = true, picture_url = '/uploads/products/r.jpg' WHERE id = $1`, ids...)
	if vs := run(t, ctx, conn); len(vs) != 0 {
		t.Fatalf("own price / picture read as broken: %+v", vs)
	}
}

// VAR-9: one code, one owner — the database refuses it every way round.
func TestFamilyBarcodeOneOwner(t *testing.T) {
	ctx := context.Background()
	conn := ltest.NewDB(t)
	ids := makeFamily(t, ctx, conn)
	refused := func(sql string, args ...any) {
		t.Helper()
		if _, err := conn.ExecContext(ctx, sql, args...); err == nil {
			t.Errorf("VAR-9: allowed %s", sql)
		}
	}
	exec(t, ctx, conn, `INSERT INTO product_barcodes (product_id, barcode, source) VALUES ($2, 'X2', 'form')`, ids...)
	refused(`UPDATE product_families SET barcode = 'B1' WHERE id = $1`, ids[3])
	refused(`UPDATE product_families SET barcode = 'X2' WHERE id = $1`, ids[3])
	exec(t, ctx, conn, `UPDATE product_families SET barcode = 'F1' WHERE id = $4`, ids...)
	refused(`UPDATE products SET barcode = 'F1' WHERE id = $1`, ids[1])
	refused(`INSERT INTO product_barcodes (product_id, barcode, source) VALUES ($1, 'F1', 'form')`, ids[1])
}

func makeFamily(t *testing.T, ctx context.Context, conn *sqlx.DB) []int64 {
	t.Helper()
	var cat, unit, fam, lModel, lColour, s21, iphone, black, blue, gold, p1, p2, p3 int64
	get(t, ctx, conn, &cat, `INSERT INTO categories (name) VALUES ('Cases') RETURNING id`)
	get(t, ctx, conn, &unit, `SELECT id FROM units ORDER BY id LIMIT 1`)
	get(t, ctx, conn, &fam, `INSERT INTO product_families (name, category_id, unit_id, selling_price) VALUES ('Case', $1, $2, 1500) RETURNING id`, cat, unit)
	get(t, ctx, conn, &lModel, `INSERT INTO family_levels (family_id, position, name) VALUES ($1, 1, 'Model') RETURNING id`, fam)
	get(t, ctx, conn, &lColour, `INSERT INTO family_levels (family_id, position, name) VALUES ($1, 2, 'Colour') RETURNING id`, fam)
	val := func(dest *int64, level int64, parent *int64, pos int, v string) {
		get(t, ctx, conn, dest, `INSERT INTO family_values (level_id, parent_value_id, position, value) VALUES ($1, $2, $3, $4) RETURNING id`, level, parent, pos, v)
	}
	val(&s21, lModel, nil, 1, "S21")
	val(&iphone, lModel, nil, 2, "iPhone")
	val(&black, lColour, nil, 1, "Black")
	val(&blue, lColour, nil, 2, "Blue")
	val(&gold, lColour, &iphone, 1, "Gold")
	prod := func(dest *int64, name string, barcode any, model, colour int64) {
		get(t, ctx, conn, dest, `INSERT INTO products (name, barcode, category_id, unit_id, selling_price, family_id) VALUES ($1, $2, $3, $4, 1500, $5) RETURNING id`, name, barcode, cat, unit, fam)
		exec(t, ctx, conn, `INSERT INTO product_variant_values (product_id, level_id, value_id) VALUES ($1, $2, $3); INSERT INTO product_variant_values (product_id, level_id, value_id) VALUES ($1, $4, $5)`,
			*dest, lModel, model, lColour, colour)
	}
	exec(t, ctx, conn, `INSERT INTO family_value_skips (parent_value_id, value_id) VALUES ($1, $2); INSERT INTO family_value_skips (parent_value_id, value_id) VALUES ($1, $3)`, iphone, black, blue)
	prod(&p1, "Case S21 Black", "B1", s21, black)
	prod(&p2, "Case S21 Blue", nil, s21, blue)
	prod(&p3, "Case iPhone Gold", nil, iphone, gold)
	return []int64{p1, p2, p3, fam, lColour, black, gold, blue}
}
