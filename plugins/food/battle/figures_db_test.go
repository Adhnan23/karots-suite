package battle

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"karots-suite/internal/ledgercheck/ltest"
)

// Food's figures are the whole shop's for a period, and a plugin's test binary
// holds one shop (ltest.Shared): these tests run one at a time (no t.Parallel)
// and check what their own actions changed (after − before), and their own
// ingredient's line exactly.

// kitchen is this test's corner of the shop: its own frozen flour (kg, Rs 200)
// with 10 kg in the store, its own barotta (a service, Rs 60) using 0.05 kg of
// it, the cashier's till open.
type kitchen struct {
	s              *ltest.Shop
	flour, barotta int64
	before         figures
	fin            finance
}

func newKitchen(t *testing.T) kitchen {
	s := ltest.Shared(t).Shop
	k := kitchen{s: s, flour: s.Product(t, "Flour "+t.Name(), "0", "10", map[string]any{"unitId": 2, "costPrice": "200"}),
		barotta: s.Service(t, "Barotta "+t.Name(), "60")}
	s.Must(t, s.Admin.Do("POST", "/api/v1/admin/stock/freeze", map[string]any{"productIds": []int64{k.flour}}, nil))
	k.recipe(t, k.barotta, k.flour, "0.05")
	var d struct {
		Summary struct{ Session *struct{ ID int64 } }
	}
	s.Must(t, s.Cashier.Do("GET", "/api/v1/till/drawer", nil, &d))
	if d.Summary.Session == nil {
		s.OpenTill(t, s.Cashier)
	}
	k.before, k.fin = k.figures(t), k.finance(t)
	return k
}

type finance struct {
	NetProfit, Losses string
	PluginIncome      []struct{ Label, Amount string }
}

func (k kitchen) finance(t *testing.T) finance {
	var f finance
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/admin/finance", nil, &f))
	return f
}

// foodLine is Finance's Food line ("0" when Finance leaves out a zero line).
func (f finance) foodLine() string {
	for _, l := range f.PluginIncome {
		if l.Label == "Kitchen used beyond the recipes" {
			return l.Amount
		}
	}
	return "0"
}

// moved is after − before, to the cent.
func moved(before, after string) string {
	return decimal.RequireFromString(after).Sub(decimal.RequireFromString(before)).StringFixed(2)
}

// mine is this test's flour line (nil = none).
func (k kitchen) mine(f figures) *line {
	for i := range f.Lines {
		if f.Lines[i].ProductID == k.flour {
			return &f.Lines[i]
		}
	}
	return nil
}

func (k kitchen) recipe(t *testing.T, dish, ingredient int64, amount string) {
	k.s.Must(t, k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/recipe", dish), map[string]any{
		"components": []map[string]any{{"productId": ingredient, "amount": amount, "mode": "per"}}, "costs": []any{}}, nil))
}

func (k kitchen) putOut(t *testing.T, c *ltest.Client, qty string) {
	k.s.Must(t, c.Do("POST", fmt.Sprintf("/api/v1/till/stock/%d/to-shelf", k.flour), map[string]string{"quantity": qty}, nil))
}

// sell rings up n barotta for cash and answers the sale and its line.
func (k kitchen) sell(t *testing.T, n int) (sale, item int64) {
	var r struct {
		ID    int64
		Items []struct{ ID int64 }
	}
	k.s.Must(t, k.s.Cashier.Do("POST", "/api/v1/till/sales", map[string]any{"saleType": "retail", "discount": "0", "discountType": "fixed",
		"items": []map[string]any{{"productId": k.barotta, "quantity": fmt.Sprint(n)}}, "payments": []map[string]string{{"method": "cash", "amount": fmt.Sprint(60 * n)}}}, &r))
	if len(r.Items) == 0 {
		k.s.Must(t, k.s.DB.GetContext(context.Background(), &item, `SELECT id FROM sale_items WHERE sale_id = $1`, r.ID))
		return r.ID, item
	}
	return r.ID, r.Items[0].ID
}

type line struct {
	ProductID                           int64
	PutOutQty, PutOutWorth, ExpectedQty string
	Ratio                               *string
}

type figures struct {
	PutOut, Should, Gap string
	Lines               []line
}

func (k kitchen) figures(t *testing.T) figures {
	var f figures
	day := time.Now().Format("2006-01-02")
	k.s.Must(t, k.s.Admin.Do("GET", "/api/v1/x/food/figures?from="+day+"&to="+day, nil, &f))
	return f
}

// FOOD-2: put out is the worth sent to the kitchen less what came back to be written off.
func TestFOOD2_PutOutNet(t *testing.T) {
	k := newKitchen(t)
	k.putOut(t, k.s.Cashier, "5")
	if f := k.figures(t); moved(k.before.PutOut, f.PutOut) != "1000.00" {
		t.Errorf("FOOD-2: put out moved %s after 5 kg at 200, want 1000.00", moved(k.before.PutOut, f.PutOut))
	}
	k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/admin/stock/damage", map[string]any{"productId": k.flour, "quantity": "1", "reason": "damage", "fromShelf": true}, nil))
	f := k.figures(t)
	if moved(k.before.PutOut, f.PutOut) != "800.00" {
		t.Errorf("FOOD-2: put out moved %s after a kitchen write-off of 1 kg, want 800.00", moved(k.before.PutOut, f.PutOut))
	}
	if l := k.mine(f); l == nil || l.PutOutQty != "4" || l.PutOutWorth != "800.00" {
		t.Errorf("FOOD-2: flour's line %+v", l)
	}
	if m := moved(k.fin.Losses, k.finance(t).Losses); m != "200.00" {
		t.Errorf("FOOD-2: the kitchen write-off shows as a loss of %s, want 200.00", m)
	}
	k.s.Audit(t)
}

// FOOD-3: should have used is the booked cost of recipe sales; a return (a loss, RET-11) and a void sale leave it.
func TestFOOD3_Should(t *testing.T) {
	k := newKitchen(t)
	sale, item := k.sell(t, 40)
	if f := k.figures(t); moved(k.before.Should, f.Should) != "400.00" {
		t.Errorf("FOOD-3: should moved %s after 40 barotta at 10, want 400.00", moved(k.before.Should, f.Should))
	}
	k.s.Must(t, k.s.Cashier.Do("POST", fmt.Sprintf("/api/v1/till/sales/%d/return", sale), map[string]any{
		"lines": []map[string]any{{"saleItemId": item, "quantity": "4"}}}, nil))
	if f := k.figures(t); moved(k.before.Should, f.Should) != "400.00" {
		t.Errorf("FOOD-3: should moved %s after 4 came back, want 400.00 (cooked; a loss)", moved(k.before.Should, f.Should))
	}
	other, _ := k.sell(t, 10)
	k.s.Must(t, sqlExec(k.s, `UPDATE sales SET status = 'void' WHERE id = $1`, other))
	if f := k.figures(t); moved(k.before.Should, f.Should) != "400.00" {
		t.Errorf("FOOD-3: with a void sale should moved %s", moved(k.before.Should, f.Should))
	}
}

// FOOD-4: gap = put out − should; Finance carries −gap and its net profit includes it.
func TestFOOD4_GapAndFinance(t *testing.T) {
	k := newKitchen(t)
	k.putOut(t, k.s.Cashier, "5")
	k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/admin/stock/damage", map[string]any{"productId": k.flour, "quantity": "1", "reason": "damage", "fromShelf": true}, nil))
	sale, item := k.sell(t, 40)
	k.s.Must(t, k.s.Cashier.Do("POST", fmt.Sprintf("/api/v1/till/sales/%d/return", sale), map[string]any{
		"lines": []map[string]any{{"saleItemId": item, "quantity": "4"}}}, nil))
	f := k.figures(t)
	if m := moved(k.before.Gap, f.Gap); m != "400.00" {
		t.Errorf("FOOD-4: gap moved %s, want 800.00 − 400.00 = 400.00", m)
	}
	fin := k.finance(t)
	if fin.foodLine() != decimal.RequireFromString(f.Gap).Neg().StringFixed(2) {
		t.Errorf("FOOD-4: Finance's Food line %s, the review's gap %s", fin.foodLine(), f.Gap)
	}
	if m := moved(k.fin.foodLine(), fin.foodLine()); m != "-400.00" {
		t.Errorf("FOOD-4: Finance's Food line moved %s, want -400.00", m)
	}
	// 2160 kept − 1000 of flour that left the store = 1160: cost 360, losses 240
	// (the write-off and the 4 returned, RET-11), −400.
	if m := moved(k.fin.NetProfit, fin.NetProfit); m != "1160.00" {
		t.Errorf("FOOD-4: net profit moved %s, want 1160.00", m)
	}
	k.s.Audit(t)
}

// FOOD-2 / FOOD-4: the first week — sales, nothing put out yet — is a negative gap, no ratio.
func TestFOOD2_FirstWeekNoPutOut(t *testing.T) {
	k := newKitchen(t)
	k.sell(t, 10)
	f := k.figures(t)
	if moved(k.before.PutOut, f.PutOut) != "0.00" || moved(k.before.Should, f.Should) != "100.00" || moved(k.before.Gap, f.Gap) != "-100.00" {
		t.Errorf("first week: %+v from %+v", f, k.before)
	}
	if l := k.mine(f); l == nil || l.Ratio != nil || l.ExpectedQty != "0.5" || l.PutOutQty != "0" {
		t.Errorf("first week line: %+v", l)
	}
}

// FOOD-1: a sales person may put out (core allows it).
func TestFOOD1_SalesPersonMayPutOut(t *testing.T) {
	k := newKitchen(t)
	if err := k.s.Admin.Do("POST", "/api/v1/admin/users", map[string]any{"name": "Runner", "phone": "0770000009", "role": "cashier", "pin": "1234", "sendsToCashier": true}, nil); err != nil && !strings.Contains(err.Error(), "phone") {
		t.Fatal(err)
	}
	k.s.Must(t, sqlExec(k.s, `UPDATE users SET must_change_pin = false WHERE phone = '0770000009'`))
	runner, err := ltest.NewClient(k.s.H, "0770000009", "1234", "food-runner")
	k.s.Must(t, err)
	k.putOut(t, runner, "2")
	if l := k.mine(k.figures(t)); l == nil || l.PutOutWorth != "400.00" {
		t.Errorf("FOOD-1: the sales person's put out reads %+v", l)
	}
	k.s.Audit(t)
}

func sqlExec(s *ltest.Shop, q string, args ...any) error {
	_, err := s.DB.ExecContext(context.Background(), q, args...)
	return err
}

// The kitchen screens' read: every recipe ingredient with its storage count, for anyone signed in.
func TestFOOD1_KitchenList(t *testing.T) {
	k := newKitchen(t)
	var got struct {
		Ingredients []struct {
			ID     int64
			Stock  string
			Frozen bool
		}
		NoRecipe []struct{ ID int64 }
	}
	bare := k.s.Service(t, "No recipe "+t.Name(), "30")
	k.s.Must(t, k.s.Cashier.Do("GET", "/api/v1/x/food/kitchen", nil, &got))
	var flour, listed bool
	for _, i := range got.Ingredients {
		flour = flour || (i.ID == k.flour && i.Frozen && i.Stock == "10.000000")
	}
	for _, i := range got.NoRecipe {
		listed = listed || i.ID == bare
	}
	if !flour || !listed {
		t.Errorf("kitchen list: flour %v, no-recipe service %v: %+v", flour, listed, got)
	}
}
