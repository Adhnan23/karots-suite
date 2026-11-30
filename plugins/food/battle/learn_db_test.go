package battle

import (
	"context"
	"fmt"
	"testing"
	"time"

	"karots-suite/internal/ledgercheck/ltest"
)

// Recipes that learn (FOOD-6, FOOD-7). Each test closes its own past weeks.

type learning struct {
	Suggestions []struct {
		ComponentID int64
		Ratio       string
		Ratios      []string
		Recipes     []struct {
			ProductID     int64
			Yield         bool
			Before, After string
		}
	}
	Creep []struct {
		RecipeID, ComponentID int64
		First, Now            string
	}
}

// later is week w counted forward from long ago: a higher w is a later week
// (and never one the review tests use).
func later(w int) time.Time { return monday(1000 - w) }

// week puts out flour, sells barotta and closes week w (later(w)) with them.
func (k kitchen) week(t *testing.T, w int, putOut string, sold int) review {
	t.Helper()
	k.putOut(t, k.s.Cashier, putOut)
	sale, _ := k.sell(t, sold)
	k.intoWeek(t, later(w), sale)
	return k.close(t, "week", later(w))
}

func (k kitchen) learning(t *testing.T) learning {
	var l learning
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/x/food/suggestions", nil, &l))
	return l
}

// suggestion is the flour's suggested ratio ("" = none).
func (k kitchen) suggestion(t *testing.T) string {
	for _, s := range k.learning(t).Suggestions {
		if s.ComponentID == k.flour {
			return s.Ratio
		}
	}
	return ""
}

func (k kitchen) decide(c *ltest.Client, what, ratio string) error {
	return c.Do("POST", fmt.Sprintf("/api/v1/x/food/suggestions/%d/%s", k.flour, what), map[string]string{"ratio": ratio}, nil)
}

// amount is a recipe's stored amount of the flour (qty per unit, or the yield).
func (k kitchen) amount(t *testing.T, dish int64) string {
	var a string
	k.s.Must(t, k.s.DB.GetContext(context.Background(), &a, `SELECT COALESCE(qty_per_unit, yield_units)::text FROM product_recipes
		WHERE product_id = $1 AND component_product_id = $2`, dish, k.flour))
	return a
}

// FOOD-6 / FOOD-7: three weeks at 1.12 suggest 1.12; Apply scales the flour in every recipe.
func TestFOOD6_ApplyScalesEveryRecipe(t *testing.T) {
	k := newKitchen(t)
	rotti := k.s.Service(t, "Rotti "+t.Name(), "80")
	k.recipe(t, rotti, k.flour, "0.08")
	bun := k.s.Service(t, "Bun "+t.Name(), "50") // one kg makes 25
	k.s.Must(t, k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/recipe", bun), map[string]any{
		"components": []map[string]any{{"productId": k.flour, "amount": "25", "mode": "yield"}}, "costs": []any{}}, nil))
	for w := 40; w < 43; w++ {
		k.week(t, w, "0.56", 10) // 10 barotta expect 0.5 kg → 1.12
	}
	l := k.learning(t)
	var found bool
	for _, s := range l.Suggestions {
		if s.ComponentID != k.flour {
			continue
		}
		found = true
		if s.Ratio != "1.1200" || len(s.Ratios) != 3 || len(s.Recipes) != 3 {
			t.Errorf("FOOD-7: suggestion %+v", s)
		}
	}
	if !found {
		t.Fatal("FOOD-7: no suggestion after three weeks at 1.12")
	}
	if err := k.decide(k.s.Cashier, "apply", "1.1200"); err == nil {
		t.Error("FOOD-6: a cashier applied")
	}
	k.s.Must(t, k.decide(k.s.Admin, "apply", "1.1200"))
	for dish, want := range map[int64]string{k.barotta: "0.056000", rotti: "0.089600", bun: "22.3214"} {
		if got := k.amount(t, dish); got != want {
			t.Errorf("FOOD-6: dish %d now %s, want %s", dish, got, want)
		}
	}
	var change struct {
		Kind, Ratio, Before, After string
		By                         int64
	}
	k.s.Must(t, k.s.DB.GetContext(context.Background(), &change, `SELECT kind, ratio::text AS ratio, before::text AS before,
		after::text AS after, by FROM food_recipe_changes WHERE component_id = $1`, k.flour))
	if change.Kind != "apply" || change.Ratio != "1.1200" || change.By == 0 ||
		change.Before != fmt.Sprintf(`{"%d": "0.05", "%d": "0.08", "%d": "25"}`, sortIDs(k.barotta, rotti, bun)...) {
		t.Errorf("FOOD-6: change row %+v", change)
	}
	if s := k.suggestion(t); s != "" {
		t.Errorf("FOOD-6: after Apply the suggestion is still %s", s)
	}
	if err := k.decide(k.s.Admin, "apply", "1.1200"); err == nil {
		t.Error("FOOD-6: applied twice")
	}
	k.s.Audit(t)
}

func sortIDs(ids ...int64) []any { // ids are made in order: already ascending
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return out
}

// FOOD-6: no Apply, no change; a stale ratio is refused; a dismissed one needs three newer reviews.
func TestFOOD6_NoApplyNoChange(t *testing.T) {
	k := newKitchen(t)
	for w := 43; w < 46; w++ {
		k.week(t, w, "0.45", 10) // 0.9
	}
	if s := k.suggestion(t); s != "0.9000" {
		t.Fatalf("FOOD-7: suggestion %q, want 0.9000", s)
	}
	if err := k.decide(k.s.Admin, "apply", "0.9100"); err == nil {
		t.Error("FOOD-6: applied a ratio that wasn't shown")
	}
	if a := k.amount(t, k.barotta); a != "0.050000" {
		t.Errorf("FOOD-6: the recipe changed with no Apply: %s", a)
	}
	k.s.Must(t, k.decide(k.s.Admin, "dismiss", "0.9000"))
	if a := k.amount(t, k.barotta); a != "0.050000" {
		t.Errorf("FOOD-6: Dismiss changed the recipe: %s", a)
	}
	for w := 46; w < 48; w++ {
		k.week(t, w, "0.45", 10)
		if s := k.suggestion(t); s != "" {
			t.Errorf("FOOD-6: dismissed suggestion back after week %d: %s", w, s)
		}
	}
	k.week(t, 48, "0.45", 10)
	if s := k.suggestion(t); s != "0.9000" {
		t.Errorf("FOOD-6: three newer reviews, suggestion %q", s)
	}
	k.s.Audit(t)
}

// FOOD-7: a review left out of learning never feeds a suggestion.
func TestFOOD7_LeftOutIgnored(t *testing.T) {
	k := newKitchen(t)
	k.week(t, 49, "0.56", 10)
	mid := k.week(t, 50, "0.56", 10)
	k.week(t, 51, "0.56", 10)
	k.s.Must(t, k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/x/food/reviews/%d/left-out", mid.ID), map[string]any{"leftOut": true, "note": "festival"}, nil))
	if s := k.suggestion(t); s != "" {
		t.Errorf("FOOD-7: a left-out review fed a suggestion: %s", s)
	}
	k.week(t, 52, "0.56", 10)
	if s := k.suggestion(t); s != "1.1200" {
		t.Errorf("FOOD-7: three counted reviews, suggestion %q", s)
	}
}

// FOOD-6: two small Applies add up to creep.
func TestFOOD6_CreepAcrossSteps(t *testing.T) {
	k := newKitchen(t)
	creeps := func() bool {
		for _, c := range k.learning(t).Creep {
			if c.ComponentID == k.flour && c.RecipeID == k.barotta {
				return true
			}
		}
		return false
	}
	for w := 53; w < 56; w++ {
		k.week(t, w, "0.56", 10)
	}
	k.s.Must(t, k.decide(k.s.Admin, "apply", "1.1200")) // 0.05 → 0.056, under 0.0575
	if creeps() {
		t.Error("FOOD-6: 0.056 from 0.05 is not creep")
	}
	for w := 56; w < 59; w++ {
		k.week(t, w, "0.6272", 10) // 10 expect 0.56 now → 1.12
	}
	k.s.Must(t, k.decide(k.s.Admin, "apply", "1.1200")) // → 0.06272
	if !creeps() {
		t.Error("FOOD-6: 0.06272 from 0.05 is creep")
	}
}

// FOOD-6 / PLG-4: a failure at any statement of an Apply leaves every recipe as it was.
func TestFOOD6_ApplyFailsWhole(t *testing.T) { // compares every table: runs alone
	s := ltest.Shared(t)
	var k kitchen
	w := 60
	s.Sweep(t, "apply", func() {
		k = newKitchen(t)
		rotti := k.s.Service(t, "Rotti "+t.Name(), "80")
		k.recipe(t, rotti, k.flour, "0.08")
		for range 3 {
			k.week(t, w, "0.56", 10)
			w++
		}
	}, func() error { return k.decide(s.Admin, "apply", "1.1200") })
}
