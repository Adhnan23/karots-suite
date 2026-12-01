package families_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"

	"karots-suite/internal/features/families"
	"karots-suite/internal/ledgercheck/ltest"
)

type fx struct {
	t   *testing.T
	ctx context.Context
	db  *sqlx.DB
	svc *families.Service
	cat int64
	uni int64
}

func newFx(t *testing.T) *fx {
	t.Helper()
	db := ltest.NewDB(t)
	f := &fx{t: t, ctx: context.Background(), db: db, svc: families.NewService(db)}
	f.get(&f.cat, `INSERT INTO categories (name) VALUES ('Cases') RETURNING id`)
	f.get(&f.uni, `SELECT id FROM units WHERE NOT allow_decimal ORDER BY id LIMIT 1`)
	return f
}

func (f *fx) get(dest any, q string, args ...any) {
	f.t.Helper()
	if err := f.db.GetContext(f.ctx, dest, q, args...); err != nil {
		f.t.Fatalf("%s: %v", q, err)
	}
}

func (f *fx) exec(q string, args ...any) {
	f.t.Helper()
	if _, err := f.db.ExecContext(f.ctx, q, args...); err != nil {
		f.t.Fatalf("%s: %v", q, err)
	}
}

func (f *fx) input(name string, levels ...families.LevelInput) families.Input {
	return families.Input{Name: name, CategoryID: f.cat, UnitID: f.uni, Selling: "1500", Wholesale: "1400", Cost: "900", Levels: levels}
}

// phoneCase: Model S21, S22, iPhone 14; Colour Black, Blue — iPhone 14's own Gold, Pink.
func (f *fx) phoneCase() int64 {
	f.t.Helper()
	id, err := f.svc.Create(f.ctx, f.input("Phone case",
		families.LevelInput{Name: "Model", Values: []string{"S21", "S22", "iPhone 14"}},
		families.LevelInput{Name: "Colour", Values: []string{"Black", "Blue"},
			Own: []families.OwnInput{{Parent: "iphone 14", Skip: []string{"Black", "Blue"}, Values: []string{"Gold", "Pink"}}}}))
	if err != nil {
		f.t.Fatal(err)
	}
	return id
}

func (f *fx) names(fam int64) []string {
	f.t.Helper()
	var out []string
	if err := f.db.SelectContext(f.ctx, &out, `SELECT name FROM products WHERE family_id = $1 ORDER BY name`, fam); err != nil {
		f.t.Fatal(err)
	}
	return out
}

func (f *fx) productID(name string) int64 {
	f.t.Helper()
	var id int64
	f.get(&id, `SELECT id FROM products WHERE name = $1`, name)
	return id
}

// VAR-1/2/3: one product per combination, named family + values.
func TestVAR1_CreateMakesEveryCombination(t *testing.T) {
	f := newFx(t)
	id := f.phoneCase()
	want := []string{"Phone case S21 Black", "Phone case S21 Blue", "Phone case S22 Black", "Phone case S22 Blue",
		"Phone case iPhone 14 Gold", "Phone case iPhone 14 Pink"}
	slices.Sort(want)
	if got := f.names(id); !slices.Equal(got, want) {
		t.Fatalf("VAR-1: %v", got)
	}
	var price, cost string
	f.get(&price, `SELECT selling_price::text FROM products WHERE name = 'Phone case S22 Blue'`)
	f.get(&cost, `SELECT cost_price::text FROM products WHERE name = 'Phone case S22 Blue'`)
	if price != "1500.00" || !strings.HasPrefix(cost, "900") {
		t.Fatalf("VAR-1/6: price %s cost %s", price, cost)
	}
	ltest.Check(t, f.ctx, f.db)

	// VAR-1: a value twice in one set is refused; nothing is kept.
	if _, err := f.svc.Create(f.ctx, f.input("Tape", families.LevelInput{Name: "Colour", Values: []string{"Red", " red "}})); err == nil {
		t.Fatal("VAR-1: Red twice was allowed")
	}
	var n int
	f.get(&n, `SELECT COUNT(*) FROM product_families WHERE name = 'Tape'`)
	if n != 0 {
		t.Fatal("VAR-23: a refused family was kept")
	}
}

// VAR-3/5: renaming the family renames every variant; the family price moves
// followers only; a price written on a variant makes it its own.
func TestVAR3_5_RenameAndPrices(t *testing.T) {
	f := newFx(t)
	id := f.phoneCase()
	f.exec(`UPDATE products SET selling_price = 1700 WHERE name = 'Phone case iPhone 14 Gold'`)
	in := f.input("Cover")
	in.Selling = "1600"
	if err := f.svc.Update(f.ctx, id, in); err != nil {
		t.Fatal(err)
	}
	var gold, blue string
	f.get(&gold, `SELECT selling_price::text FROM products WHERE name = 'Cover iPhone 14 Gold'`)
	f.get(&blue, `SELECT selling_price::text FROM products WHERE name = 'Cover S21 Blue'`)
	if gold != "1700.00" || blue != "1600.00" {
		t.Fatalf("VAR-5: own %s, follower %s", gold, blue)
	}
	// A direct rename of a variant can't stick (VAR-3).
	f.exec(`UPDATE products SET name = 'Something' WHERE name = 'Cover S21 Blue'`)
	if got := f.names(id); !slices.Contains(got, "Cover S21 Blue") {
		t.Fatalf("VAR-3: %v", got)
	}
	// Own price off → back on the family price.
	f.exec(`UPDATE products SET own_price = false WHERE name = 'Cover iPhone 14 Gold'`)
	f.get(&gold, `SELECT selling_price::text FROM products WHERE name = 'Cover iPhone 14 Gold'`)
	if gold != "1600.00" {
		t.Fatalf("VAR-5: own price off left %s", gold)
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-4: a shared field changed on one variant (a category merge, a plugin) moves
// the whole family.
func TestVAR4_SharedFieldMovesFamily(t *testing.T) {
	f := newFx(t)
	id := f.phoneCase()
	var other int64
	f.get(&other, `INSERT INTO categories (name) VALUES ('Covers') RETURNING id`)
	f.exec(`UPDATE products SET category_id = $1, tax_rate = 5 WHERE name = 'Phone case S21 Black'`, other)
	var n int
	f.get(&n, `SELECT COUNT(*) FROM products WHERE family_id = $1 AND (category_id <> $2 OR tax_rate <> 5)`, id, other)
	if n != 0 {
		t.Fatalf("VAR-4: %d variants left behind", n)
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-10/11: a level added gives every variant its value; removed only when single.
func TestVAR10_11_Levels(t *testing.T) {
	f := newFx(t)
	id := f.phoneCase()
	if err := f.svc.AddLevel(f.ctx, id, "Size", "Standard"); err != nil {
		t.Fatal(err)
	}
	if got := f.names(id); !slices.Contains(got, "Phone case S22 Blue Standard") || len(got) != 6 {
		t.Fatalf("VAR-10: %v", got)
	}
	fam, _ := f.svc.Get(f.ctx, id)
	if err := f.svc.RemoveLevel(f.ctx, id, fam.Levels[1].ID); err == nil {
		t.Fatal("VAR-11: removed Colour with many values")
	}
	if err := f.svc.RemoveLevel(f.ctx, id, fam.Levels[2].ID); err != nil {
		t.Fatal(err)
	}
	if got := f.names(id); !slices.Contains(got, "Phone case S22 Blue") || len(got) != 6 {
		t.Fatalf("VAR-11: %v", got)
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-12/13: a value added makes its variants; a value renamed renames; a value
// removed releases its variants — kept on with history, turned off without.
func TestVAR12_13_Values(t *testing.T) {
	f := newFx(t)
	id := f.phoneCase()
	fam, _ := f.svc.Get(f.ctx, id)
	colour := fam.Levels[1]
	var black, blue int64
	for _, v := range colour.Values {
		switch {
		case v.Parent == 0 && v.Text == "Black":
			black = v.ID
		case v.Parent == 0 && v.Text == "Blue":
			blue = v.ID
		}
	}
	s21Blue := f.productID("Phone case S21 Blue")
	// History without stock: a count that found nothing.
	f.exec(`INSERT INTO stock_movements (product_id, type, quantity, cost, user_id) VALUES ($1, 'adjust', 0, 0, (SELECT MIN(id) FROM users))`, s21Blue)
	// Black → Noir, Blue removed, Red added.
	err := f.svc.SetValues(f.ctx, id, colour.ID, nil, []families.ValueEdit{{ID: black, Text: "Noir"}, {Text: "Red"}})
	if err != nil {
		t.Fatal(err)
	}
	got := f.names(id)
	for _, w := range []string{"Phone case S21 Noir", "Phone case S22 Red", "Phone case iPhone 14 Gold"} {
		if !slices.Contains(got, w) {
			t.Fatalf("VAR-12: no %s in %v", w, got)
		}
	}
	if slices.Contains(got, "Phone case S21 Blue") {
		t.Fatalf("VAR-13: Blue still in the family: %v", got)
	}
	var on bool
	f.get(&on, `SELECT is_active FROM products WHERE id = $1 AND family_id IS NULL`, s21Blue)
	if !on {
		t.Fatal("VAR-13: a variant with stock was turned off")
	}
	f.get(&on, `SELECT is_active FROM products WHERE name = 'Phone case S22 Blue' AND family_id IS NULL`)
	if on {
		t.Fatal("VAR-13: a variant with nothing stayed on")
	}
	_ = blue
	ltest.Check(t, f.ctx, f.db)
}

// VAR-15: leaving keeps the name and price as the product's own.
func TestVAR15_Leave(t *testing.T) {
	f := newFx(t)
	id := f.phoneCase()
	pid := f.productID("Phone case S22 Black")
	if err := f.svc.Leave(f.ctx, pid); err != nil {
		t.Fatal(err)
	}
	in := f.input("Cover")
	in.Selling = "1999"
	if err := f.svc.Update(f.ctx, id, in); err != nil {
		t.Fatal(err)
	}
	var name, price string
	f.get(&name, `SELECT name FROM products WHERE id = $1`, pid)
	f.get(&price, `SELECT selling_price::text FROM products WHERE id = $1`, pid)
	if name != "Phone case S22 Black" || price != "1500.00" {
		t.Fatalf("VAR-15: %s at %s", name, price)
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-5 (user, 2026-12-01): sizes cost different — a value's price decides its
// variants, the family price the rest, an own price beats both.
func TestVAR5_ValuePrices(t *testing.T) {
	f := newFx(t)
	in := f.input("Atlas marker",
		families.LevelInput{Name: "Size", Values: []string{"S", "M", "L"}, Prices: []string{"120", "", "180"}},
		families.LevelInput{Name: "Colour", Values: []string{"Black", "Blue"}})
	in.Selling = "150"
	id, err := f.svc.Create(f.ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	price := func(name string) string {
		var p string
		f.get(&p, `SELECT selling_price::text FROM products WHERE name = $1`, name)
		return p
	}
	if price("Atlas marker S Blue") != "120.00" || price("Atlas marker M Black") != "150.00" || price("Atlas marker L Blue") != "180.00" {
		t.Fatalf("VAR-5: S %s M %s L %s", price("Atlas marker S Blue"), price("Atlas marker M Black"), price("Atlas marker L Blue"))
	}
	ltest.Check(t, f.ctx, f.db)

	// L goes up: every L moves; an L with its own price keeps it; the family price moves only M.
	f.exec(`UPDATE products SET selling_price = 199 WHERE name = 'Atlas marker L Black'`)
	fam, _ := f.svc.Get(f.ctx, id)
	size := fam.Levels[0]
	edits := []families.ValueEdit{}
	for _, v := range size.Values {
		p := map[string]string{"S": "120", "M": "", "L": "200"}[v.Text]
		edits = append(edits, families.ValueEdit{ID: v.ID, Text: v.Text, Price: p})
	}
	if err := f.svc.SetValues(f.ctx, id, size.ID, nil, edits); err != nil {
		t.Fatal(err)
	}
	in.Selling = "160"
	in.Levels = nil
	if err := f.svc.Update(f.ctx, id, in); err != nil {
		t.Fatal(err)
	}
	if price("Atlas marker L Blue") != "200.00" || price("Atlas marker L Black") != "199.00" || price("Atlas marker M Blue") != "160.00" || price("Atlas marker S Black") != "120.00" {
		t.Fatalf("VAR-5: L Blue %s, L Black (own) %s, M %s, S %s", price("Atlas marker L Blue"), price("Atlas marker L Black"), price("Atlas marker M Blue"), price("Atlas marker S Black"))
	}
	// A price written straight on a variant equal to its value's price isn't "own".
	f.exec(`UPDATE products SET selling_price = 120 WHERE name = 'Atlas marker S Blue'`)
	var own bool
	f.get(&own, `SELECT own_price FROM products WHERE name = 'Atlas marker S Blue'`)
	if own {
		t.Fatal("VAR-5: its value's price made it own")
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-5/6: a value's wholesale follows like its price; its cost fills new variants.
func TestVAR5_6_ValueWholesaleAndCost(t *testing.T) {
	f := newFx(t)
	in := f.input("Marker",
		families.LevelInput{Name: "Size", Values: []string{"S", "L"}, Prices: []string{"", "180"}, Whole: []string{"", "160"}, Costs: []string{"", "130"}})
	if _, err := f.svc.Create(f.ctx, in); err != nil {
		t.Fatal(err)
	}
	var s, l struct {
		Sell  string `db:"selling_price"`
		Whole string `db:"wholesale_price"`
		Cost  string `db:"cost_price"`
	}
	f.get(&s, `SELECT selling_price::text, wholesale_price::text, cost_price::text FROM products WHERE name = 'Marker S'`)
	f.get(&l, `SELECT selling_price::text, wholesale_price::text, cost_price::text FROM products WHERE name = 'Marker L'`)
	if s.Sell != "1500.00" || s.Whole != "1400.00" || !strings.HasPrefix(s.Cost, "900") || l.Sell != "180.00" || l.Whole != "160.00" || !strings.HasPrefix(l.Cost, "130") {
		t.Fatalf("VAR-5/6: S %+v L %+v", s, l)
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-2 (user, 2026-12-01): a parent's own values add to the shared ones; leaving a
// shared one out releases those variants, ticking it back makes them again.
func TestVAR2_ExtrasAndLeftOut(t *testing.T) {
	f := newFx(t)
	id, err := f.svc.Create(f.ctx, f.input("Marker",
		families.LevelInput{Name: "Size", Values: []string{"S", "L"}},
		families.LevelInput{Name: "Colour", Values: []string{"Red", "Black"}, Own: []families.OwnInput{{Parent: "S", Values: []string{"Green"}}}}))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.names(id); !slices.Equal(got, []string{"Marker L Black", "Marker L Red", "Marker S Black", "Marker S Green", "Marker S Red"}) {
		t.Fatalf("VAR-2: %v", got)
	}
	fam, _ := f.svc.Get(f.ctx, id)
	var l, red int64
	for _, v := range fam.Levels[0].Values {
		if v.Text == "L" {
			l = v.ID
		}
	}
	for _, v := range fam.Levels[1].Values {
		if v.Text == "Red" {
			red = v.ID
		}
	}
	if err := f.svc.SetSkips(f.ctx, id, fam.Levels[1].ID, l, []int64{red}); err != nil {
		t.Fatal(err)
	}
	if got := f.names(id); slices.Contains(got, "Marker L Red") || len(got) != 4 {
		t.Fatalf("VAR-2: left out L Red: %v", got)
	}
	if err := f.svc.SetSkips(f.ctx, id, fam.Levels[1].ID, l, nil); err != nil {
		t.Fatal(err)
	}
	if got := f.names(id); !slices.Contains(got, "Marker L Red") {
		t.Fatalf("VAR-2: ticked back: %v", got)
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-20: lists fold rows by the family Of names; a product outside a family isn't in it.
func TestVAR20_FamilyOfProducts(t *testing.T) {
	t.Parallel()
	f := newFx(t)
	fam := f.phoneCase()
	var variant, loose int64
	f.get(&variant, `SELECT id FROM products WHERE family_id = $1 ORDER BY id LIMIT 1`, fam)
	f.get(&loose, `INSERT INTO products (name, category_id, unit_id, selling_price) VALUES ('Charger', $1, $2, 500) RETURNING id`, f.cat, f.uni)
	got, err := f.svc.Of(f.ctx, []int64{variant, loose})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[variant] != (families.Ref{ID: fam, Name: "Phone case"}) {
		t.Fatalf("Of = %+v, want only the variant in Phone case #%d", got, fam)
	}
}
