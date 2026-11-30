package battle

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"karots-suite/internal/ledgercheck/ltest"
)

// Simple Food (FOOD-14–16): a kitchen item bought and put out, a dish with no recipe,
// food cost %, and counts of what was left. Each test uses its own far-past week.

type week struct {
	PutOut, Should, Gap, FoodSales string
	Trusted                        bool
	NoRecipe                       []struct{ Name, Plates string }
	LeftBefore, LeftAfter          *string
	Used                           string
	Counted                        bool
	FoodCost, Usual                *string
	Lines                          []line
}

func (k kitchen) page(t *testing.T, from time.Time) week {
	var w week
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/x/food/figures?from="+day(from)+"&to="+day(from.AddDate(0, 0, 6)), nil, &w))
	return w
}

// simpleShop: rice set up as a kitchen item (Rs 200 / kg, 20 kg in), fried rice a dish with no
// recipe at Rs 300; 10 kg put out and 20 plates sold, all moved into week w.
func simpleShop(t *testing.T, w time.Time) (kitchen, int64) {
	k := newKitchen(t)
	rice := k.s.Product(t, "Rice "+t.Name(), "0", "20", map[string]any{"unitId": 2, "costPrice": "200"})
	k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/x/food/kitchen/setup", map[string]any{"productIds": []int64{rice}}, nil))
	r := k
	r.flour, r.barotta = rice, k.s.Service(t, "Fried rice "+t.Name(), "300")
	r.putOut(t, k.s.Cashier, "10")
	var sale struct{ ID int64 }
	k.s.Must(t, k.s.Cashier.Do("POST", "/api/v1/till/sales", map[string]any{"saleType": "retail", "discount": "0", "discountType": "fixed",
		"items": []map[string]any{{"productId": r.barotta, "quantity": "20"}}, "payments": []map[string]string{{"method": "cash", "amount": "6000"}}}, &sale))
	r.intoWeek(t, w, sale.ID)
	return r, rice
}

// FOOD-14 / FOOD-16: spent, food sales and food cost %; a dish with no recipe leaves no ratio.
func TestFOOD14_FoodCost(t *testing.T) {
	w := later(400)
	k, _ := simpleShop(t, w)
	got := k.page(t, w)
	if got.PutOut != "2000.00" || got.FoodSales != "6000.00" || got.FoodCost == nil || *got.FoodCost != "33.3" || got.Used != "2000.00" || got.Counted {
		t.Errorf("FOOD-14: %+v (food cost %v)", got, got.FoodCost)
	}
	if got.Trusted || len(got.NoRecipe) != 1 || got.NoRecipe[0].Plates != "20" {
		t.Errorf("FOOD-16: trusted %v, no-recipe dishes %+v", got.Trusted, got.NoRecipe)
	}
	for _, l := range got.Lines {
		if l.Ratio != nil {
			t.Errorf("FOOD-16: a ratio with a no-recipe dish sold: %+v", l)
		}
	}
	k.s.Audit(t)
}

// FOOD-15: counts on the day before and the last day turn spent into used; replacing a day's count.
func TestFOOD15_Counts(t *testing.T) {
	w := later(401)
	k, rice := simpleShop(t, w)
	count := func(d time.Time, qty string) error {
		return k.s.Admin.Do("POST", "/api/v1/x/food/counts", map[string]any{"day": day(d), "lines": []map[string]any{{"productId": rice, "qty": qty}}}, nil)
	}
	k.s.Must(t, count(w.AddDate(0, 0, -1), "2")) // 400 left before
	// No count of its own yet: the latest count by its end is the same one, so used = spent.
	if got := k.page(t, w); got.Used != "2000.00" || got.Counted || got.LeftBefore == nil || *got.LeftBefore != "400.00" {
		t.Errorf("FOOD-15: one count only: %+v", got)
	}
	k.s.Must(t, count(w.AddDate(0, 0, 6), "5"))
	k.s.Must(t, count(w.AddDate(0, 0, 6), "4")) // counted again: replaces → 800 left after
	got := k.page(t, w)
	if got.Used != "1600.00" || !got.Counted || *got.FoodCost != "26.7" { // 2000 + 400 − 800
		t.Errorf("FOOD-15: used %v, food cost %v", got.Used, got.FoodCost)
	}
	// Finance's Kitchen costs follow the count, and two weeks add up to the fortnight:
	// the 800 left moves into the next week, never twice.
	kitchen := func(from, to time.Time) string {
		var f finance
		k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/admin/finance?from="+day(from)+"&to="+day(to), nil, &f))
		return f.foodLine()
	}
	next := w.AddDate(0, 0, 7)
	k.putOut(t, k.s.Cashier, "1") // 200 put out in the next week
	k.intoWeek(t, next)
	a, b, both := kitchen(w, w.AddDate(0, 0, 6)), kitchen(next, next.AddDate(0, 0, 6)), kitchen(w, next.AddDate(0, 0, 6))
	sum := decimal.RequireFromString(a).Add(decimal.RequireFromString(b))
	if a != "-1600.00" || b != "-200.00" || !sum.Equal(decimal.RequireFromString(both)) { // 200 + 800 − 800; 2200 + 400 − 800
		t.Errorf("FOOD-15: Finance's kitchen costs %s, then %s, together %s", a, b, both)
	}
	var n int
	k.s.Must(t, k.s.DB.GetContext(context.Background(), &n, `SELECT count(*) FROM food_counts WHERE day = $1`, day(w.AddDate(0, 0, 6))))
	if n != 1 {
		t.Errorf("FOOD-15: %d counts for one day", n)
	}
	before := ltest.State(t, k.s.DB)
	for name, err := range map[string]error{
		"a product that isn't the kitchen's": k.s.Admin.Do("POST", "/api/v1/x/food/counts", map[string]any{"day": day(w), "lines": []map[string]any{{"productId": k.barotta, "qty": "1"}}}, nil),
		"a day to come":                      k.s.Admin.Do("POST", "/api/v1/x/food/counts", map[string]any{"day": day(time.Now().AddDate(0, 0, 3)), "lines": []map[string]any{}}, nil),
		"a negative quantity":                count(w, "-1"),
		"the cashier":                        k.s.Cashier.Do("POST", "/api/v1/x/food/counts", map[string]any{"day": day(w), "lines": []map[string]any{}}, nil),
	} {
		if se, ok := err.(*ltest.StatusError); !ok || se.Code >= 500 {
			t.Errorf("FOOD-15 %s: %v, want a clear refusal", name, err)
		}
	}
	if ch := ltest.Changed(before, ltest.State(t, k.s.DB)); len(ch) > 0 {
		t.Errorf("FOOD-15: refusals changed %v", ch)
	}
	k.s.Audit(t)
}

// FOOD-14: Market buy's set-up is for people who take in deliveries; it freezes and hides the item.
func TestFOOD14_SetUp(t *testing.T) {
	k := newKitchen(t)
	oil := k.s.Product(t, "Oil "+t.Name(), "0", "0", nil)
	if err := k.s.Cashier.Do("POST", "/api/v1/x/food/kitchen/setup", map[string]any{"productIds": []int64{oil}}, nil); err == nil {
		t.Error("FOOD-14: a cashier who doesn't take in deliveries set up an item")
	}
	k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/x/food/kitchen/setup", map[string]any{"productIds": []int64{oil}}, nil))
	var got struct{ Frozen, NotForSale bool }
	k.s.Must(t, k.s.DB.GetContext(context.Background(), &got, `SELECT stock_frozen AS frozen, not_for_sale AS notforsale FROM products WHERE id = $1`, oil))
	if !got.Frozen || !got.NotForSale {
		t.Errorf("FOOD-14: set up gives frozen %v, not for sale %v", got.Frozen, got.NotForSale)
	}
}

// PLG-4: a failure at any statement of a count leaves nothing behind.
func TestFOOD15_CountSweep(t *testing.T) { // compares every table: runs alone
	s := ltest.Shared(t)
	k := newKitchen(t)
	n := 500
	s.Sweep(t, "count", func() { n++ }, func() error {
		return s.Admin.Do("POST", "/api/v1/x/food/counts", map[string]any{"day": day(later(n)), "lines": []map[string]any{{"productId": k.flour, "qty": fmt.Sprint(n % 7)}}}, nil)
	})
}
