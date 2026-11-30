package battle

import (
	"context"
	"fmt"
	"testing"

	"karots-suite/internal/ledgercheck/ltest"
)

// The Menu (FOOD-12) and Swap (FOOD-13).

type menu struct {
	Dishes []struct {
		ID         int64
		Name       string
		Price      string
		CategoryID int64
		Cost       string
		Editable   bool
		Lines      []struct {
			ProductID int64
			Amount    string
		}
	}
}

func (k kitchen) menu(t *testing.T) menu {
	var m menu
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/x/food/menu", nil, &m))
	return m
}

func dishBody(name, price string, cat int64, lines ...map[string]any) map[string]any {
	return map[string]any{"name": name, "price": price, "categoryId": cat, "lines": lines}
}

// FOOD-12: a new dish with a new ingredient, in one save; its cost per plate; an edit keeps the cost lines.
func TestFOOD12_NewDishAndEdit(t *testing.T) {
	k := newKitchen(t)
	cheese := "Cheese " + t.Name()
	var saved struct{ ID int64 }
	k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/x/food/menu", dishBody("Cheese kottu "+t.Name(), "900", k.s.Cat,
		map[string]any{"productId": k.flour, "amount": "0.15"},
		map[string]any{"productId": 0, "amount": "0.05", "new": map[string]any{"name": cheese, "unitId": 2, "categoryId": k.s.Cat, "cost": "2000"}}), &saved))
	var made struct {
		ID                 int64
		Frozen, NotForSale bool
	}
	k.s.Must(t, k.s.DB.GetContext(context.Background(), &made, `SELECT id, stock_frozen AS frozen, not_for_sale AS notforsale FROM products WHERE name = $1`, cheese))
	if !made.Frozen || !made.NotForSale {
		t.Errorf("FOOD-12: the new ingredient is frozen %v, not for sale %v", made.Frozen, made.NotForSale)
	}
	find := func() (cost, price string, lines int) {
		for _, d := range k.menu(t).Dishes {
			if d.ID == saved.ID {
				return d.Cost, d.Price, len(d.Lines)
			}
		}
		t.Fatal("FOOD-12: the dish isn't on the menu")
		return
	}
	if cost, price, n := find(); cost != "130.00" || price != "900.00" || n != 2 { // 0.15 × 200 + 0.05 × 2000
		t.Errorf("FOOD-12: dish cost %s, price %s, %d lines", cost, price, n)
	}
	// A cost line set in Services stays when the Menu saves the dish.
	k.s.Must(t, k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/recipe", saved.ID), map[string]any{
		"components": []map[string]any{{"productId": k.flour, "amount": "0.15", "mode": "per"}, {"productId": made.ID, "amount": "0.05", "mode": "per"}},
		"costs":      []map[string]any{{"label": "Gas", "amount": "10"}}}, nil))
	k.s.Must(t, k.s.Admin.Do("PUT", fmt.Sprintf("/api/v1/x/food/menu/%d", saved.ID), dishBody("Cheese kottu "+t.Name(), "950", k.s.Cat,
		map[string]any{"productId": made.ID, "amount": "0.06"}), nil))
	if cost, price, n := find(); cost != "120.00" || price != "950.00" || n != 1 {
		t.Errorf("FOOD-12: after the edit cost %s, price %s, %d lines", cost, price, n)
	}
	var gas int
	k.s.Must(t, k.s.DB.GetContext(context.Background(), &gas, `SELECT count(*) FROM product_recipe_costs WHERE product_id = $1`, saved.ID))
	if gas != 1 {
		t.Error("FOOD-12: the Menu's save dropped the recipe's cost line")
	}
	k.s.Audit(t)
}

// FOOD-12: bad dishes are refused and change nothing.
func TestFOOD12_Refusals(t *testing.T) {
	k := newKitchen(t)
	bun := k.s.Service(t, "Bun "+t.Name(), "50")
	k.s.Must(t, k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/recipe", bun), map[string]any{
		"components": []map[string]any{{"productId": k.flour, "amount": "25", "mode": "yield"}}, "costs": []any{}}, nil))
	ok := map[string]any{"productId": k.flour, "amount": "0.1"}
	before := ltest.State(t, k.s.DB)
	for _, x := range []struct {
		name string
		do   func() error
	}{
		{"no name", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/menu", dishBody(" ", "100", k.s.Cat, ok), nil)
		}},
		{"negative price", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/menu", dishBody("x", "-1", k.s.Cat, ok), nil)
		}},
		{"no category", func() error { return k.s.Admin.Do("POST", "/api/v1/x/food/menu", dishBody("x", "100", 0, ok), nil) }},
		{"zero amount", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/menu", dishBody("x", "100", k.s.Cat, map[string]any{"productId": k.flour, "amount": "0"}), nil)
		}},
		{"a dish as an ingredient", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/menu", dishBody("x", "100", k.s.Cat, map[string]any{"productId": k.barotta, "amount": "1"}), nil)
		}},
		{"a new ingredient with no unit", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/menu", dishBody("x", "100", k.s.Cat, ok,
				map[string]any{"productId": 0, "amount": "1", "new": map[string]any{"name": "Salt", "unitId": 0, "categoryId": k.s.Cat, "cost": "1"}}), nil)
		}},
		{"a makes-n dish", func() error {
			return k.s.Admin.Do("PUT", fmt.Sprintf("/api/v1/x/food/menu/%d", bun), dishBody("Bun", "50", k.s.Cat, ok), nil)
		}},
		{"cashier", func() error {
			return k.s.Cashier.Do("POST", "/api/v1/x/food/menu", dishBody("x", "100", k.s.Cat, ok), nil)
		}},
		{"swap to itself", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/menu/swap", map[string]any{"from": k.flour, "to": k.flour, "factor": "1"}, nil)
		}},
		{"swap to a dish", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/menu/swap", map[string]any{"from": k.flour, "to": k.barotta, "factor": "1"}, nil)
		}},
		{"swap factor 0", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/menu/swap", map[string]any{"from": k.flour, "to": bun, "factor": "0"}, nil)
		}},
		{"swap back of nothing", func() error { return k.s.Admin.Do("POST", "/api/v1/x/food/menu/swaps/999999/back", nil, nil) }},
	} {
		if err := x.do(); err == nil {
			t.Errorf("FOOD-12 %s: accepted", x.name)
		} else if se, ok := err.(*ltest.StatusError); !ok || se.Code >= 500 {
			t.Errorf("FOOD-12 %s: %v, want a clear 4xx", x.name, err)
		}
	}
	if ch := ltest.Changed(before, ltest.State(t, k.s.DB)); len(ch) > 0 {
		t.Errorf("FOOD-12: refusals changed %v", ch)
	}
}

// FOOD-13: swap the flour for atta at 1.25 × in every dish; swap back gives the amounts exactly.
func TestFOOD13_SwapAndBack(t *testing.T) {
	k := newKitchen(t)
	rotti := k.s.Service(t, "Rotti "+t.Name(), "80")
	k.recipe(t, rotti, k.flour, "0.08")
	atta := k.s.Product(t, "Atta "+t.Name(), "0", "5", map[string]any{"unitId": 2, "costPrice": "260"})
	for w := 200; w < 203; w++ {
		k.week(t, w, "0.56", 10) // three old weeks that would suggest 1.12 for the flour
	}
	k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/x/food/menu/swap", map[string]any{"from": k.flour, "to": atta, "factor": "1.25"}, nil))
	flour := k.flour
	k.flour = atta // amount() reads k.flour's line
	for dish, want := range map[int64]string{k.barotta: "0.062500", rotti: "0.100000"} {
		if got := k.amount(t, dish); got != want {
			t.Errorf("FOOD-13: dish %d atta %s, want %s", dish, got, want)
		}
	}
	var swaps []struct {
		ID       int64
		From, To int64
		Dishes   int
	}
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/x/food/menu/swaps", nil, &swaps))
	var sw int64
	for _, x := range swaps {
		if x.To == atta && x.Dishes == 2 {
			sw = x.ID
		}
	}
	if sw == 0 {
		t.Fatalf("FOOD-13: the swap isn't offered back: %+v", swaps)
	}
	k.s.Must(t, k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/x/food/menu/swaps/%d/back", sw), nil, nil))
	k.flour = flour
	for dish, want := range map[int64]string{k.barotta: "0.050000", rotti: "0.080000"} {
		if got := k.amount(t, dish); got != want {
			t.Errorf("FOOD-13: swapped back, dish %d flour %s, want %s", dish, got, want)
		}
	}
	if err := k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/x/food/menu/swaps/%d/back", sw), nil, nil); err == nil {
		t.Error("FOOD-13: swapped back twice")
	}
	// Learning starts fresh: the old weeks no longer suggest for the flour.
	if s := k.suggestion(t); s != "" {
		t.Errorf("FOOD-13: after a swap the old weeks still suggest %s", s)
	}
	k.s.Audit(t)
}

// FOOD-13: a dish already using B adds A's share to its B line.
func TestFOOD13_SwapIntoAnExistingLine(t *testing.T) {
	k := newKitchen(t)
	atta := k.s.Product(t, "Atta "+t.Name(), "0", "5", map[string]any{"unitId": 2, "costPrice": "260"})
	k.s.Must(t, k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/recipe", k.barotta), map[string]any{
		"components": []map[string]any{{"productId": k.flour, "amount": "0.05", "mode": "per"}, {"productId": atta, "amount": "0.02", "mode": "per"}}, "costs": []any{}}, nil))
	k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/x/food/menu/swap", map[string]any{"from": k.flour, "to": atta, "factor": "1", "dishIds": []int64{k.barotta}}, nil))
	var lines []string
	k.s.Must(t, k.s.DB.SelectContext(context.Background(), &lines, `SELECT component_product_id || ':' || qty_per_unit FROM product_recipes WHERE product_id = $1`, k.barotta))
	if len(lines) != 1 || lines[0] != fmt.Sprintf("%d:0.070000", atta) {
		t.Errorf("FOOD-13: barotta's lines %v", lines)
	}
	// Swap back: the flour at its amount, the atta back to its own 0.02.
	var id int64
	k.s.Must(t, k.s.DB.GetContext(context.Background(), &id, `SELECT id FROM food_recipe_changes WHERE to_component_id = $1 AND back_of IS NULL`, atta))
	k.s.Must(t, k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/x/food/menu/swaps/%d/back", id), nil, nil))
	lines = nil
	k.s.Must(t, k.s.DB.SelectContext(context.Background(), &lines, `SELECT component_product_id || ':' || qty_per_unit FROM product_recipes
		WHERE product_id = $1 ORDER BY component_product_id`, k.barotta))
	if want := []string{fmt.Sprintf("%d:0.050000", k.flour), fmt.Sprintf("%d:0.020000", atta)}; fmt.Sprint(lines) != fmt.Sprint(want) {
		t.Errorf("FOOD-13: swapped back, barotta's lines %v, want %v", lines, want)
	}
	k.s.Audit(t)
}

// PLG-4: a failure at any statement of a Menu save or a swap leaves nothing behind.
func TestFOOD12_SaveAndSwapSweep(t *testing.T) { // compares every table: runs alone
	s := ltest.Shared(t)
	var k kitchen
	n := 0
	s.Sweep(t, "dish with a new ingredient", func() { k = newKitchen(t); n++ }, func() error {
		return s.Admin.Do("POST", "/api/v1/x/food/menu", dishBody(fmt.Sprintf("Sweep dish %d", n), "500", k.s.Cat,
			map[string]any{"productId": k.flour, "amount": "0.1"},
			map[string]any{"productId": 0, "amount": "1", "new": map[string]any{"name": fmt.Sprintf("Sweep salt %d", n), "unitId": 1, "categoryId": k.s.Cat, "cost": "5"}}), nil)
	})
	var atta int64
	s.Sweep(t, "swap", func() {
		k = newKitchen(t)
		atta = k.s.Product(t, fmt.Sprintf("Sweep atta %d", n), "0", "5", map[string]any{"unitId": 2, "costPrice": "260"})
		n++
	}, func() error {
		return s.Admin.Do("POST", "/api/v1/x/food/menu/swap", map[string]any{"from": k.flour, "to": atta, "factor": "1.1"}, nil)
	})
	var sw int64
	s.Sweep(t, "swap back", func() {
		k = newKitchen(t)
		atta = k.s.Product(t, fmt.Sprintf("Sweep atta %d", n), "0", "5", map[string]any{"unitId": 2, "costPrice": "260"})
		n++
		k.s.Must(t, s.Admin.Do("POST", "/api/v1/x/food/menu/swap", map[string]any{"from": k.flour, "to": atta, "factor": "1.1"}, nil))
		k.s.Must(t, k.s.DB.GetContext(context.Background(), &sw, `SELECT id FROM food_recipe_changes WHERE to_component_id = $1`, atta))
	}, func() error {
		return s.Admin.Do("POST", fmt.Sprintf("/api/v1/x/food/menu/swaps/%d/back", sw), nil, nil)
	})
}
