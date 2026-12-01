package families_test

import (
	"slices"
	"testing"

	"karots-suite/internal/features/families"
	"karots-suite/internal/features/products"
	"karots-suite/internal/ledgercheck/ltest"
)

func (f *fx) product(name, price string) int64 {
	f.t.Helper()
	var id int64
	f.get(&id, `INSERT INTO products (name, category_id, unit_id, selling_price, wholesale_price) VALUES ($1, $2, $3, $4, 1400) RETURNING id`,
		name, f.cat, f.uni, price)
	return id
}

func (f *fx) history(id int64) {
	f.t.Helper()
	f.exec(`INSERT INTO stock_movements (product_id, type, quantity, cost, user_id) VALUES ($1, 'adjust', 0, 0, (SELECT MIN(id) FROM users))`, id)
}

// VAR-14: existing products keep their ids and history, are renamed, a differing
// price stays their own; the preview shows it all and writes nothing.
func TestVAR14_MakeAFamily(t *testing.T) {
	f := newFx(t)
	a, b, c := f.product("Shoe X size 40", "1500"), f.product("shoe x 41", "1500"), f.product("Shoe X 42 big", "1700")
	f.history(c)
	in := families.GroupInput{Input: f.input("Shoe X"), LevelNames: []string{"Size"}, Members: []families.Member{
		{ProductID: a, Values: []string{"40"}}, {ProductID: b, Values: []string{"41"}}, {ProductID: c, Values: []string{"42"}}}}
	p, err := f.svc.GroupPreview(f.ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Members) != 3 || len(p.Refused) != 0 || len(p.New) != 0 || !p.Members[2].OwnPrice || p.Members[0].NewName != "Shoe X 40" {
		t.Fatalf("VAR-14 preview: %+v", p)
	}
	var n int
	f.get(&n, `SELECT COUNT(*) FROM product_families`)
	if n != 0 {
		t.Fatal("VAR-14: the preview saved a family")
	}
	id, err := f.svc.Group(f.ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.names(id); !slices.Equal(got, []string{"Shoe X 40", "Shoe X 41", "Shoe X 42"}) {
		t.Fatalf("VAR-14: %v", got)
	}
	var price string
	f.get(&price, `SELECT selling_price::text FROM products WHERE id = $1 AND family_id = $2`, c, id)
	if price != "1700.00" {
		t.Fatalf("VAR-14: own price became %s", price)
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-14: a parent with different values gets them as its own; no extra products.
func TestVAR14_IrregularLevels(t *testing.T) {
	f := newFx(t)
	a, b, c := f.product("Case S21 Black", "1500"), f.product("Case S21 Blue", "1500"), f.product("Case iPhone Gold", "1500")
	id, err := f.svc.Group(f.ctx, families.GroupInput{Input: f.input("Case"), LevelNames: []string{"Model", "Colour"},
		Members: []families.Member{{ProductID: a, Values: []string{"S21", "Black"}}, {ProductID: b, Values: []string{"S21", "Blue"}},
			{ProductID: c, Values: []string{"iPhone", "Gold"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.names(id); len(got) != 3 {
		t.Fatalf("VAR-14: made extra variants: %v", got)
	}
	ltest.Check(t, f.ctx, f.db)
}

// VAR-14: who can't join, and why (review focus 3).
func TestVAR14_Refused(t *testing.T) {
	f := newFx(t)
	fam := f.phoneCase()
	inFam := f.productID("Phone case S21 Black")
	var dec int64
	f.get(&dec, `SELECT id FROM units WHERE allow_decimal ORDER BY id LIMIT 1`)
	other := f.product("Rope 1", "100")
	f.exec(`UPDATE products SET unit_id = $2 WHERE id = $1`, other, dec)
	f.history(other)
	fresh := f.product("Rope 2", "100")
	p, err := f.svc.GroupPreview(f.ctx, families.GroupInput{Input: f.input("Rope"), LevelNames: []string{"No"},
		Members: []families.Member{{ProductID: inFam, Values: []string{"1"}}, {ProductID: other, Values: []string{"2"}},
			{ProductID: fresh, Values: []string{"3"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Refused) != 2 || p.Refused[0].Why != "it is already in a family" || p.Refused[1].Why != "it is counted in another unit" {
		t.Fatalf("VAR-14: %+v", p.Refused)
	}
	if _, err := f.svc.Group(f.ctx, families.GroupInput{Input: f.input("Rope"), LevelNames: []string{"No"},
		Members: []families.Member{{ProductID: other, Values: []string{"2"}}}}); err == nil {
		t.Fatal("VAR-14: saved with a refused product")
	}
	_ = fam
	ltest.Check(t, f.ctx, f.db)
}

// VAR-16: a merged-away variant leaves its family; the kept one keeps its own.
func TestVAR16_Merge(t *testing.T) {
	f := newFx(t)
	id := f.phoneCase()
	from := f.productID("Phone case S22 Blue")
	into := f.product("Blue case old", "1200")
	if err := products.NewService(f.db).Merge(f.ctx, from, into, ""); err != nil {
		t.Fatal(err)
	}
	var fam *int64
	f.get(&fam, `SELECT family_id FROM products WHERE id = $1`, from)
	if fam != nil {
		t.Fatal("VAR-16: the retired product stayed in the family")
	}
	if got := f.names(id); len(got) != 5 {
		t.Fatalf("VAR-16: %v", got)
	}
	ltest.Check(t, f.ctx, f.db)
}
