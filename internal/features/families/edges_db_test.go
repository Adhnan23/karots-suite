package families_test

import (
	"strings"
	"testing"

	"karots-suite/internal/apperr"
	"karots-suite/internal/features/families"
	"karots-suite/internal/ledgercheck/ltest"
)

// The edges `make mutate` found untested (2026-12-01): limits, refusals and the
// paths only Edit family's rarer actions take.

func code(err error) string {
	if err == nil {
		return ""
	}
	if e, ok := apperr.As(err); ok {
		return e.Code
	}
	return "raw: " + err.Error()
}

// VAR-1: what a family takes — a category and a unit, warranty up to 600 months,
// values up to 60 letters.
func TestVAR1_Limits(t *testing.T) {
	f := newFx(t)
	try := func(name string, edit func(*families.Input)) error {
		in := f.input(name, families.LevelInput{Name: "Size", Values: []string{"S"}})
		edit(&in)
		_, err := f.svc.Create(f.ctx, in)
		return err
	}
	for _, c := range []struct {
		name string
		edit func(*families.Input)
		want string
	}{
		{"No category", func(in *families.Input) { in.CategoryID = 0 }, "VALIDATION_ERROR"},
		{"No unit", func(in *families.Input) { in.UnitID = 0 }, "VALIDATION_ERROR"},
		{"Warranty 600", func(in *families.Input) { in.WarrantyMonths = 600 }, ""},
		{"Warranty 601", func(in *families.Input) { in.WarrantyMonths = 601 }, "VALIDATION_ERROR"},
		{"Value 60", func(in *families.Input) { in.Levels[0].Values = []string{strings.Repeat("v", 60)} }, ""},
		{"Value 61", func(in *families.Input) { in.Levels[0].Values = []string{strings.Repeat("v", 61)} }, "VALIDATION_ERROR"},
	} {
		if got := code(try(c.name, c.edit)); got != c.want {
			t.Errorf("VAR-1 %s: %q, want %q", c.name, got, c.want)
		}
	}
}

// VAR-1: 500 variants is the most a family makes.
func TestVAR1_FiveHundredVariants(t *testing.T) {
	f := newFx(t)
	vals := func(prefix string, n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = prefix + string(rune('A'+i/10)) + string(rune('0'+i%10))
		}
		return out
	}
	_, err := f.svc.Create(f.ctx, f.input("Grid", families.LevelInput{Name: "Row", Values: vals("r", 20)}, families.LevelInput{Name: "Col", Values: vals("c", 25)}))
	if err != nil {
		t.Fatalf("VAR-1: 20 × 25 = 500 refused: %v", err)
	}
	_, err = f.svc.Create(f.ctx, f.input("Grid big", families.LevelInput{Name: "Row", Values: vals("r", 21)}, families.LevelInput{Name: "Col", Values: vals("c", 25)}))
	if code(err) != "VALIDATION_ERROR" {
		t.Fatalf("VAR-1: 525 variants: %v", err)
	}
}

// VAR-9: a family barcode a product has is refused with why, on New and on Edit;
// Edit of a family that isn't there says so.
func TestVAR9_BarcodeRefusedWithWhy(t *testing.T) {
	f := newFx(t)
	p := f.product("Loose tape", "100")
	f.exec(`UPDATE products SET barcode = 'DUP-1' WHERE id = $1`, p)
	in := f.input("Tape", families.LevelInput{Name: "Colour", Values: []string{"Red"}})
	in.Barcode = "DUP-1"
	if _, err := f.svc.Create(f.ctx, in); code(err) != "CONFLICT" {
		t.Fatalf("VAR-9 New: %v", err)
	}
	in.Barcode = ""
	id, err := f.svc.Create(f.ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	in.Barcode = "DUP-1"
	if err := f.svc.Update(f.ctx, id, in); code(err) != "CONFLICT" {
		t.Fatalf("VAR-9 Edit: %v", err)
	}
	if err := f.svc.Update(f.ctx, id+1000, f.input("Ghost")); code(err) != "NOT_FOUND" {
		t.Fatalf("Edit of no family: %v", err)
	}
}

// VAR-5: a new family price with "reprice the stock" clears the lot prices of the
// variants that follow it, never of one with its own price.
func TestVAR5_RepriceStock(t *testing.T) {
	f := newFx(t)
	id := f.phoneCase()
	follows, follows2, own := f.productID("Phone case S21 Black"), f.productID("Phone case S22 Black"), f.productID("Phone case S21 Blue")
	f.exec(`UPDATE products SET own_price = true, selling_price = 1700 WHERE id = $1`, own)
	for _, p := range []int64{follows, follows2, own} {
		f.exec(`INSERT INTO stock_batches (product_id, qty_received, qty_remaining, cost_price, selling_price) VALUES ($1, 5, 5, 900, 1500)`, p)
	}
	in := f.input("Phone case")
	in.Selling, in.RepriceStock = "1600", true
	if err := f.svc.Update(f.ctx, id, in); err != nil {
		t.Fatal(err)
	}
	var a, a2, b string
	f.get(&a, `SELECT selling_price::text FROM stock_batches WHERE product_id = $1`, follows)
	f.get(&a2, `SELECT selling_price::text FROM stock_batches WHERE product_id = $1`, follows2)
	f.get(&b, `SELECT selling_price::text FROM stock_batches WHERE product_id = $1`, own)
	if a != "0.00" || a2 != "0.00" || b != "1500.00" {
		t.Fatalf("VAR-5 reprice: followers' lots %s, %s (want 0.00), own-price lot %s (want 1500.00)", a, a2, b)
	}
}

// VAR-11: the first level goes when it has one value; a level whose next one leaves
// values out, or has a parent's own, stays until that's undone; an unknown level is not found.
func TestVAR11_RemoveLevelEdges(t *testing.T) {
	f := newFx(t)
	capID, err := f.svc.Create(f.ctx, f.input("Cap", families.LevelInput{Name: "Colour", Values: []string{"Red"}}, families.LevelInput{Name: "Size", Values: []string{"S", "M"}}))
	if err != nil {
		t.Fatal(err)
	}
	fam, _ := f.svc.Get(f.ctx, capID)
	if err := f.svc.RemoveLevel(f.ctx, capID, fam.Levels[1].ID+fam.Levels[0].ID+1000); code(err) != "NOT_FOUND" {
		t.Fatalf("VAR-11 unknown level: %v", err)
	}
	if err := f.svc.RemoveLevel(f.ctx, capID, fam.Levels[0].ID); err != nil {
		t.Fatalf("VAR-11 first level, one value: %v", err)
	}
	if got := strings.Join(f.names(capID), ", "); got != "Cap M, Cap S" {
		t.Fatalf("VAR-11: %s", got)
	}

	for _, c := range []struct {
		name string
		own  families.OwnInput
	}{
		{"Hat", families.OwnInput{Parent: "Red", Skip: []string{"S"}}},
		{"Glove", families.OwnInput{Parent: "Red", Values: []string{"XL"}}},
	} {
		id, err := f.svc.Create(f.ctx, f.input(c.name, families.LevelInput{Name: "Colour", Values: []string{"Red"}},
			families.LevelInput{Name: "Size", Values: []string{"S", "M"}, Own: []families.OwnInput{c.own}}))
		if err != nil {
			t.Fatal(err)
		}
		fam, _ := f.svc.Get(f.ctx, id)
		if err := f.svc.RemoveLevel(f.ctx, id, fam.Levels[0].ID); code(err) != "VALIDATION_ERROR" {
			t.Fatalf("VAR-11 %s: %v", c.name, err)
		}
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-2: only a value of the level before can leave values out; leaving two out at
// once releases both variants (VAR-13).
func TestVAR2_SkipsEdges(t *testing.T) {
	f := newFx(t)
	id := f.phoneCase()
	fam, _ := f.svc.Get(f.ctx, id)
	colour := fam.Levels[1]
	var s21, black, blue int64
	for _, v := range fam.Levels[0].Values {
		if v.Text == "S21" {
			s21 = v.ID
		}
	}
	for _, v := range colour.Values {
		switch {
		case v.Parent == 0 && v.Text == "Black":
			black = v.ID
		case v.Parent == 0 && v.Text == "Blue":
			blue = v.ID
		}
	}
	if err := f.svc.SetSkips(f.ctx, id, colour.ID+fam.Levels[0].ID+1000, s21, []int64{blue}); code(err) != "VALIDATION_ERROR" {
		t.Fatalf("VAR-2: a level that isn't there: %v", err)
	}
	if err := f.svc.SetSkips(f.ctx, id, colour.ID, black, []int64{blue}); code(err) != "VALIDATION_ERROR" {
		t.Fatalf("VAR-2: a colour as the parent: %v", err)
	}
	if err := f.svc.SetSkips(f.ctx, id, colour.ID, s21, []int64{black, blue}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"Phone case S21 Black", "Phone case S21 Blue"} {
		var fid *int64
		f.get(&fid, `SELECT family_id FROM products WHERE id = $1`, f.productID(n))
		if fid != nil {
			t.Fatalf("VAR-13: %s still in the family", n)
		}
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-5: only a variant has an own price to switch.
func TestVAR5_OwnOnlyForVariants(t *testing.T) {
	f := newFx(t)
	p := f.product("Loose cable", "300")
	on := true
	if err := f.svc.SetOwn(f.ctx, p, &on, nil); code(err) != "VALIDATION_ERROR" {
		t.Fatalf("VAR-5 own price on a loose product: %v", err)
	}
}

// VAR-14: the preview names each shared field a member will take from the family.
func TestVAR14_PreviewNamesChanges(t *testing.T) {
	f := newFx(t)
	a, b := f.product("Mug Red", "500"), f.product("Mug Blue", "500")
	var other, sup, sup2 int64
	f.get(&other, `INSERT INTO categories (name) VALUES ('Kitchen') RETURNING id`)
	f.get(&sup, `INSERT INTO suppliers (name) VALUES ('Mug Co') RETURNING id`)
	f.get(&sup2, `INSERT INTO suppliers (name) VALUES ('Cup Co') RETURNING id`)
	f.exec(`UPDATE products SET preferred_supplier_id = $2 WHERE id = $1`, a, sup)
	f.exec(`UPDATE products SET category_id = $2, preferred_supplier_id = $3, warranty_months = 6, picture_url = 'uploads/products/x.jpg' WHERE id = $1`, b, other, sup2)
	in := f.input("Mug")
	in.SupplierID = &sup // Mug Red has it already; Mug Blue's other supplier changes
	p, err := f.svc.GroupPreview(f.ctx, families.GroupInput{Input: in, LevelNames: []string{"Colour"},
		Members: []families.Member{{ProductID: a, Values: []string{"Red"}}, {ProductID: b, Values: []string{"Blue"}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range p.Members {
		got := strings.Join(m.Changes, ",")
		if m.ProductID == a && got != "" {
			t.Fatalf("VAR-14 Mug Red changes %q", got)
		}
		if m.ProductID == b && got != "category,supplier,warranty,picture" {
			t.Fatalf("VAR-14 Mug Blue changes %q", got)
		}
	}
}

// VAR-18: a family's card at the till: its name and every active variant's stock.
func TestVAR18_Tiles(t *testing.T) {
	f := newFx(t)
	id := f.phoneCase()
	f.exec(`INSERT INTO stock (product_id, quantity) VALUES ($1, 4) ON CONFLICT (product_id) DO UPDATE SET quantity = 4`, f.productID("Phone case S21 Black"))
	tiles, err := f.svc.Tiles(f.ctx, []int64{id})
	if err != nil {
		t.Fatal(err)
	}
	if tl := tiles[id]; tl.Name != "Phone case" || !tl.Stock.Equal(tl.Stock.Truncate(0)) || tl.Stock.IntPart() != 4 {
		t.Fatalf("VAR-18 tile: %+v", tl)
	}
}
