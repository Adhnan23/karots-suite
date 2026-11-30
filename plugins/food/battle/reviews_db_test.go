package battle

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"karots-suite/internal/datetime"
	"karots-suite/internal/ledgercheck"
	"karots-suite/internal/ledgercheck/ltest"
)

// Closed reviews (FOOD-5). Each test closes its own past week (weeks are shop-wide
// and close once), so each picks a different one.

type review struct {
	ID                          int64
	Kind, FromDay, ToDay        string
	PutOut, Should, Gap, Profit string
	LeftOut                     bool
	Note                        string
	Lines                       []line
}

// monday is the Monday n weeks before this week's, in the shop's days.
func monday(n int) time.Time {
	now := time.Now().In(datetime.Location)
	d := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, datetime.Location)
	return d.AddDate(0, 0, -((int(d.Weekday())+6)%7)-7*n)
}

func js(v any) string { b, _ := json.Marshal(v); return string(b) }

func day(t time.Time) string { return t.Format("2006-01-02") }

// intoWeek moves this test's flour movements of the last hour and these sales to the Wednesday of week w.
func (k kitchen) intoWeek(t *testing.T, w time.Time, sales ...int64) {
	at := w.AddDate(0, 0, 2).Add(12 * time.Hour)
	k.s.Must(t, sqlExec(k.s, `UPDATE stock_movements SET created_at = $2 WHERE product_id = $1 AND type = 'to_shelf'
		AND created_at > now() - interval '1 hour'`, k.flour, at))
	for _, id := range sales {
		k.s.Must(t, sqlExec(k.s, `UPDATE sales SET created_at = $2 WHERE id = $1`, id, at))
	}
}

func (k kitchen) close(t *testing.T, kind string, from time.Time) review {
	var r review
	k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": kind, "fromDay": day(from)}, &r))
	return r
}

func (k kitchen) stored(t *testing.T, id int64) review {
	var rs []review
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/x/food/reviews", nil, &rs))
	for _, r := range rs {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("review %d not listed", id)
	return review{}
}

// FOOD-5: a closed week keeps its figures when later sales, recipes and prices change.
func TestFOOD5_ClosedNeverChanges(t *testing.T) {
	k := newKitchen(t)
	w := monday(10)
	k.putOut(t, k.s.Cashier, "5")
	sale, _ := k.sell(t, 40)
	k.intoWeek(t, w, sale)
	got := k.close(t, "week", w)
	if got.PutOut != "1000.00" || got.Should != "400.00" || got.Gap != "600.00" || got.FromDay != day(w) || got.ToDay != day(w.AddDate(0, 0, 6)) {
		t.Fatalf("FOOD-5: closed %+v", got)
	}
	var live figures
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/x/food/figures?from="+day(w)+"&to="+day(w.AddDate(0, 0, 6)), nil, &live))
	if live.Gap != got.Gap {
		t.Errorf("FOOD-5: closed gap %s, the figures for that week %s", got.Gap, live.Gap)
	}
	// Later: another sale lands in that week, the recipe and the flour's cost change.
	late, _ := k.sell(t, 10)
	k.intoWeek(t, w, late)
	k.recipe(t, k.barotta, k.flour, "0.08")
	k.s.Must(t, sqlExec(k.s, `UPDATE products SET cost_price = 250 WHERE id = $1`, k.flour))
	if after := k.stored(t, got.ID); js(after) != js(got) {
		t.Errorf("FOOD-5: closed review moved\n%+v\n%+v", got, after)
	}
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/x/food/figures?from="+day(w)+"&to="+day(w.AddDate(0, 0, 6)), nil, &live))
	if live.Should == got.Should {
		t.Error("the live figures should have moved (the test proves nothing)")
	}
	if again := k.close(t, "week", w); again.ID != got.ID || again.Should != got.Should {
		t.Errorf("FOOD-5: closing again gave %+v", again)
	}
	k.s.Audit(t)
}

// FOOD-5: closing the same week twice, or two at once, is one review.
func TestFOOD5_CloseTwiceOnce(t *testing.T) {
	k := newKitchen(t)
	w := monday(11)
	a, b := k.close(t, "week", w), k.close(t, "week", w)
	if a.ID != b.ID {
		t.Errorf("FOOD-5: twice gave %d and %d", a.ID, b.ID)
	}
	w2 := monday(12)
	ids := make([]int64, 4)
	var wg sync.WaitGroup
	for i := range ids {
		wg.Go(func() {
			var r review
			if err := k.s.Admin.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": "week", "fromDay": day(w2)}, &r); err != nil {
				t.Error(err)
			}
			ids[i] = r.ID
		})
	}
	wg.Wait()
	var n int
	k.s.Must(t, k.s.DB.GetContext(context.Background(), &n, `SELECT count(*) FROM food_reviews WHERE kind = 'week' AND from_day = $1`, day(w2)))
	if n != 1 || len(slices.Compact(slices.Clone(ids))) != 1 {
		t.Errorf("FOOD-5: four at once → %d rows, ids %v", n, ids)
	}
	k.s.Audit(t)
}

// FOOD-5: a period not over, a wrong start day, a manager or cashier closing — refused, nothing stored.
func TestFOOD5_Refusals(t *testing.T) {
	k := newKitchen(t)
	before := ltest.State(t, k.s.DB)
	thisMonth := time.Now().In(datetime.Location)
	for _, x := range []struct {
		name string
		do   func() error
	}{
		{"this week", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": "week", "fromDay": day(monday(0))}, nil)
		}},
		{"this month", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": "month", "fromDay": thisMonth.Format("2006-01") + "-01"}, nil)
		}},
		{"a Tuesday", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": "week", "fromDay": day(monday(13).AddDate(0, 0, 1))}, nil)
		}},
		{"a month from the 2nd", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": "month", "fromDay": "2026-01-02"}, nil)
		}},
		{"a fortnight", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": "fortnight", "fromDay": day(monday(13))}, nil)
		}},
		{"bad date", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": "week", "fromDay": "13/01/2026"}, nil)
		}},
		{"cashier closes", func() error {
			return k.s.Cashier.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": "week", "fromDay": day(monday(13))}, nil)
		}},
		{"left out, no such review", func() error {
			return k.s.Admin.Do("POST", "/api/v1/x/food/reviews/999999/left-out", map[string]any{"leftOut": true, "note": "x"}, nil)
		}},
	} {
		if err := x.do(); err == nil {
			t.Errorf("FOOD-5 %s: accepted", x.name)
		} else if se, ok := err.(*ltest.StatusError); !ok || se.Code >= 500 {
			t.Errorf("FOOD-5 %s: %v, want a clear 4xx", x.name, err)
		}
	}
	if ch := ltest.Changed(before, ltest.State(t, k.s.DB)); len(ch) > 0 {
		t.Errorf("FOOD-5: refusals changed %v", ch)
	}
}

// FOOD-5: leaving a review out of learning changes only that (and needs a note).
func TestFOOD5_LeftOutOnlyChangesThat(t *testing.T) {
	k := newKitchen(t)
	w := monday(14)
	k.putOut(t, k.s.Cashier, "2")
	k.intoWeek(t, w)
	r := k.close(t, "week", w)
	path := fmt.Sprintf("/api/v1/x/food/reviews/%d/left-out", r.ID)
	if err := k.s.Admin.Do("POST", path, map[string]any{"leftOut": true, "note": " "}, nil); err == nil {
		t.Error("FOOD-5: left out with no note was accepted")
	}
	if err := k.s.Cashier.Do("POST", path, map[string]any{"leftOut": true, "note": "festival"}, nil); err == nil {
		t.Error("FOOD-5: a cashier left a review out")
	}
	k.s.Must(t, k.s.Admin.Do("POST", path, map[string]any{"leftOut": true, "note": "festival week"}, nil))
	want := r
	want.LeftOut, want.Note = true, "festival week"
	if got := k.stored(t, r.ID); js(got) != js(want) {
		t.Errorf("FOOD-5: left out changed more\n%+v\n%+v", want, got)
	}
	k.s.Must(t, k.s.Admin.Do("POST", path, map[string]any{"leftOut": false}, nil))
	if got := k.stored(t, r.ID); js(got) != js(r) {
		t.Errorf("FOOD-5: back in is not as it was\n%+v\n%+v", r, got)
	}
	k.s.Audit(t)
}

// PLG-4: a failure at any statement of a close leaves nothing behind.
func TestFOOD5_CloseSweep(t *testing.T) { // compares every table: runs alone
	s := ltest.Shared(t)
	k := newKitchen(t)
	n := 20
	var w time.Time
	s.Sweep(t, "close", func() {
		n++
		w = monday(n)
		k.putOut(t, k.s.Cashier, "0.1")
		k.intoWeek(t, w)
	}, func() error {
		return s.Admin.Do("POST", "/api/v1/x/food/reviews", map[string]string{"kind": "week", "fromDay": day(w)}, nil)
	})
}

// Each Food check fires on a review that breaks it.
func TestFOOD_LedgerChecksFire(t *testing.T) {
	k := newKitchen(t)
	w := monday(15)
	k.putOut(t, k.s.Cashier, "3")
	sale, _ := k.sell(t, 20)
	k.intoWeek(t, w, sale)
	r := k.close(t, "week", w)
	fires := func(rule, q string, args ...any) {
		t.Helper()
		ctx := context.Background()
		tx := k.s.DB.MustBeginTx(ctx, nil)
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
		vs, err := ledgercheck.Run(ctx, tx)
		k.s.Must(t, err)
		for _, v := range vs {
			if v.Rule == rule {
				return
			}
		}
		t.Errorf("%s did not fire on: %s", rule, q)
	}
	fires("FOOD-4", `UPDATE food_reviews SET gap = gap + 1 WHERE id = $1`, r.ID)
	fires("FOOD-2", `UPDATE food_reviews SET put_out = put_out + 1, gap = gap + 1 WHERE id = $1`, r.ID)
	fires("FOOD-6", `UPDATE food_review_lines SET ratio = ratio + 1 WHERE review_id = $1 AND product_id = $2`, r.ID, k.flour)
	fires("FOOD-6", `UPDATE food_review_lines SET ratio = NULL WHERE review_id = $1 AND product_id = $2`, r.ID, k.flour)
	fires("FOOD-5", `UPDATE food_reviews SET left_out = true WHERE id = $1`, r.ID)
	fires("FOOD-5", `UPDATE food_reviews SET from_day = from_day + 1, to_day = to_day + 1 WHERE id = $1`, r.ID)
	fires("FOOD-11", `UPDATE products SET merged_into_id = $2 WHERE id = $1`, k.flour, k.barotta)
	k.s.Audit(t)
}
