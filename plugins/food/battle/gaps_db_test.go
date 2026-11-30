package battle

import (
	"fmt"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"karots-suite/internal/ledgercheck/ltest"
)

// What make mutate's survivors showed untested (2026-11-30). Each test uses its own far-past week.

// FOOD-14: the page's guide is the 28 days before, spent and sold the same way.
func TestFOOD14_UsualIsTheFourWeeksBefore(t *testing.T) {
	w := later(700)
	k, rice := simpleShop(t, w) // 2000 spent, 6000 sold in week w
	if got := k.page(t, w.AddDate(0, 0, 7)); got.Usual == nil || *got.Usual != "33.3" {
		t.Errorf("FOOD-14: usual %v, want 33.3 from the week before", got.Usual)
	}
	// Counted the same way (FOOD-15): 200 left the day before the four weeks, 800 at their end → 1400 used.
	for d, qty := range map[int]string{-22: "1", 6: "4"} {
		k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/x/food/counts", map[string]any{"day": day(w.AddDate(0, 0, d)), "lines": []map[string]any{{"productId": rice, "qty": qty}}}, nil))
	}
	if got := k.page(t, w.AddDate(0, 0, 7)); got.Usual == nil || *got.Usual != "23.3" {
		t.Errorf("FOOD-14: usual %v after counts, want 23.3 ((2000 + 200 − 800) ÷ 6000)", got.Usual)
	}
	if got := k.page(t, w.AddDate(0, 0, 35)); got.Usual != nil && *got.Usual != "" {
		t.Errorf("FOOD-14: usual %v five weeks on, want none", *got.Usual)
	}
}

// FOOD-15: a count the day after a period is the next period's; the count sheet shows a day's count.
func TestFOOD15_CountAfterThePeriod(t *testing.T) {
	w := later(704)
	k, rice := simpleShop(t, w)
	next := w.AddDate(0, 0, 7)
	k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/x/food/counts", map[string]any{"day": day(next), "lines": []map[string]any{{"productId": rice, "qty": "5"}}}, nil))
	if got := k.page(t, w); got.Used != "2000.00" || got.Counted {
		t.Errorf("FOOD-15: the next Monday's count moved week w: %+v", got)
	}
	var sheet []struct {
		ID   int64
		Qty  string
		Unit string
		Name string
		Cost string
	}
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/x/food/counts?day="+day(next), nil, &sheet))
	found := false
	for _, r := range sheet {
		if r.ID == rice {
			found = r.Qty != "" && decimal.RequireFromString(r.Qty).Equal(decimal.NewFromInt(5)) && r.Cost == "200.0000"
		}
	}
	if !found {
		t.Errorf("FOOD-15: the count sheet for %s doesn't show 5 of rice at 200: %+v", day(next), sheet)
	}
	if err := k.s.Admin.Do("GET", "/api/v1/x/food/counts?day=next-monday", nil, &sheet); err == nil {
		t.Error("FOOD-15: a count sheet for a day that isn't a date")
	}
}

// FOOD-4: a closed review's profit is Finance's net profit for its days, the kitchen line included.
func TestFOOD4_ReviewProfitIsFinances(t *testing.T) {
	k := newKitchen(t)
	r := k.week(t, 702, "0.5", 10)
	var f finance
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/admin/finance?from="+r.FromDay+"&to="+r.ToDay, nil, &f))
	if r.Profit != f.NetProfit || r.Profit == "0.00" {
		t.Errorf("FOOD-4: the review's profit %s, Finance's %s", r.Profit, f.NetProfit)
	}
}

// A refusal says what's wrong: the week or the month that isn't over, a review kind, a swap a "makes n" line stops.
func TestFOOD_RefusalsSayWhy(t *testing.T) {
	k := newKitchen(t)
	msg := func(err error) string {
		if se, ok := err.(*ltest.StatusError); ok && se.Code < 500 {
			return se.Msg
		}
		return fmt.Sprintf("not a clear refusal: %v", err)
	}
	if m := msg(k.s.Admin.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": "week", "fromDay": day(monday(0))}, nil)); !strings.Contains(m, "week isn't over") {
		t.Errorf("FOOD-5: this week: %q", m)
	}
	var set map[string]any
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/x/food/settings", nil, &set))
	set["reviewKind"] = "day"
	if m := msg(k.s.Admin.Do("PUT", "/api/v1/x/food/settings", set, nil)); !strings.Contains(m, "week or a month") {
		t.Errorf("Food settings: a review by the day: %q", m)
	}
	// The new ingredient sorts first in the dish's recipe (lines are by name): the swap still sees it there.
	for _, c := range []struct{ name, fromMode, toMode string }{{"makes-n new ingredient", "per", "yield"}, {"makes-n old ingredient", "yield", "per"}} {
		yeast := k.s.Product(t, "A yeast "+c.name, "0", "0", map[string]any{"unitId": 2, "costPrice": "50"})
		dish := k.s.Service(t, "Loaf "+c.name, "100")
		amount := map[string]string{"per": "0.1", "yield": "20"}
		k.s.Must(t, k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/recipe", dish), map[string]any{"components": []map[string]any{
			{"productId": yeast, "amount": amount[c.toMode], "mode": c.toMode}, {"productId": k.flour, "amount": amount[c.fromMode], "mode": c.fromMode}}, "costs": []any{}}, nil))
		before := ltest.State(t, k.s.DB)
		err := k.s.Admin.Do("POST", "/api/v1/x/food/menu/swap", map[string]any{"from": k.flour, "to": yeast, "factor": "1", "dishIds": []int64{dish}}, nil)
		if m := msg(err); !strings.Contains(m, "line already uses both") {
			t.Errorf("FOOD-13 %s: %q", c.name, m)
		}
		if ch := ltest.Changed(before, ltest.State(t, k.s.DB)); len(ch) > 0 {
			t.Errorf("FOOD-13 %s: the refusal changed %v", c.name, ch)
		}
	}
}
