package battle

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"pgregory.net/rapid"

	"karots-suite/internal/datetime"
	"karots-suite/internal/ledgercheck/ltest"
)

// Random kitchen days (docs/rules/plugins/food.md): Kitchen buys straight to the
// kitchen and into the store at changing prices (one the drawer can't cover is
// refused whole, FOOD-8), put out from the store oldest lot first, dishes (one with
// a recipe) and a drink sold, a plate sent back, counts of what's left yesterday and
// today (a day's count replaced), Detailed switched on and off. After every step the
// auditor runs, the store holds what the machine says (sales never touch it, FOOD-1)
// and today's Food page is held to the machine's books: spent (FOOD-2), food sales
// and food cost % (FOOD-14), used after counts (FOOD-15).
//
// A plugin is one per process (its handlers read the last server built), so shops
// never run side by side here. In make test the machine shares the binary's one shop:
// each run makes its own items and dishes and holds the page to what it read when it
// began. A long run (make battle: -run Battle, the machine alone in its process) takes
// a fresh shop per run, one after another, so the auditor after every step stays
// small (on one shop for 20,000 steps it slowed to minutes a run).
func TestBattleFood(t *testing.T) {
	steps := 200
	if n, err := strconv.Atoi(os.Getenv("KS_BATTLE_STEPS")); err == nil && n > 0 {
		steps = n
	}
	checks, per := 3, 40
	if steps > 200 {
		checks, per = steps/100, 100
	}
	for k, v := range map[string]int{"rapid.checks": checks, "rapid.steps": per} {
		if f := flag.Lookup(k); f != nil && f.Value.String() == f.DefValue {
			f.Value.Set(strconv.Itoa(v)) //nolint:errcheck
		}
	}
	// Kitchen buy is for people who take in deliveries: the shop's cashier, for this test only.
	grant := func(t ltest.T, s *ltest.Shop, on bool) {
		_, err := s.DB.Exec(`UPDATE users SET can_handle_suppliers = $1 WHERE phone = '0770000002'`, on)
		s.Must(t, err)
	}
	var shared *ltest.Shop
	if steps <= 200 {
		shared = ltest.Shared(t).Shop
		grant(t, shared, true)
		t.Cleanup(func() { grant(t, shared, false) })
	}
	run := 0
	rapid.Check(t, func(rt *rapid.T) {
		run++
		s := shared
		if s == nil {
			s = ltest.NewShop(rt)
			grant(rt, s, true)
		}
		m := newFoodMachine(rt, s, run)
		rt.Repeat(map[string]func(*rapid.T){
			"":         m.check,
			"Buy":      m.buy,
			"PutOut":   m.putOut,
			"Sell":     m.sell,
			"SendBack": m.sendBack,
			"Count":    m.count,
			"Detailed": m.detailed,
		})
	})
}

type fLot struct{ qty, cost decimal.Decimal }

type fItem struct {
	name string
	id   int64
	lots []fLot // in the store, oldest first
}

func (i *fItem) stored() decimal.Decimal {
	t := decimal.Zero
	for _, l := range i.lots {
		t = t.Add(l.qty)
	}
	return t
}

type fSold struct {
	item  int64
	price decimal.Decimal
	left  int // plates not yet sent back
}

type foodMachine struct {
	s                     *ltest.Shop
	market                int64
	items                 []*fItem
	barotta, kottu, drink int64
	spent, sales, drawer  decimal.Decimal
	plates                []*fSold
	counts                map[string]decimal.Decimal // day → worth counted
	prior                 *decimal.Decimal           // the latest count before yesterday, as the run found it
	detailedOn            bool
	today, yesterday      string
}

var dishPrice = map[string]decimal.Decimal{"barotta": decimal.NewFromInt(60), "kottu": decimal.NewFromInt(900), "drink": decimal.NewFromInt(200)}

func newFoodMachine(t *rapid.T, s *ltest.Shop, run int) *foodMachine {
	now := time.Now().In(datetime.Location)
	m := &foodMachine{s: s, counts: map[string]decimal.Decimal{},
		today: now.Format(time.DateOnly), yesterday: now.AddDate(0, 0, -1).Format(time.DateOnly)}
	name := func(n string) string { return fmt.Sprintf("M%d %s", run, n) }
	for _, it := range []struct{ name, cost string }{{"Flour", "200"}, {"Chicken", "1200"}} {
		m.items = append(m.items, &fItem{name: it.name, id: s.Product(t, name(it.name), "0", "0", map[string]any{"unitId": 2, "costPrice": it.cost})})
	}
	s.Must(t, s.Admin.Do("POST", "/api/v1/x/food/kitchen/setup", map[string]any{"productIds": []int64{m.items[0].id, m.items[1].id}}, nil))
	var sup struct{ ID int64 }
	s.Must(t, s.Admin.Do("POST", "/api/v1/admin/suppliers", map[string]any{"name": name("Market"), "phone": fmt.Sprintf("011%07d", run)}, &sup))
	m.market = sup.ID
	m.setting(t, "marketSupplierId", sup.ID)
	m.barotta, m.kottu = s.Service(t, name("Barotta"), "60"), s.Service(t, name("Kottu"), "900")
	s.Must(t, s.Admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/recipe", m.kottu), map[string]any{"components": []map[string]any{
		{"productId": m.items[0].id, "amount": "0.15", "mode": "per"}, {"productId": m.items[1].id, "amount": "0.12", "mode": "per"}}, "costs": []any{}}, nil))
	m.drink = s.Product(t, name("Cola"), "200", "1000", nil)
	// The shop as this run finds it: the till (opened once), today's page, the days' counts.
	var d struct {
		Summary struct {
			Session  *struct{ ID int64 }
			Expected string
		}
	}
	s.Must(t, s.Cashier.Do("GET", "/api/v1/till/drawer", nil, &d))
	if d.Summary.Session == nil {
		s.Must(t, s.Cashier.Do("POST", "/api/v1/till/drawer/open", map[string]any{"breakdown": map[string]int{"5000": 100}}, nil))
		s.Must(t, s.Cashier.Do("GET", "/api/v1/till/drawer", nil, &d))
	}
	m.drawer = decimal.RequireFromString(d.Summary.Expected)
	w := m.page(t)
	m.spent, m.sales = decimal.RequireFromString(w.PutOut), decimal.RequireFromString(w.FoodSales)
	var older []decimal.Decimal
	s.Must(t, s.DB.Select(&older, `SELECT COALESCE((SELECT SUM(l.worth) FROM food_count_lines l WHERE l.count_id = c.id), 0)
		FROM food_counts c WHERE c.day < $1 ORDER BY c.day DESC LIMIT 1`, m.yesterday))
	if len(older) == 1 {
		m.prior = &older[0]
	}
	for _, day := range []string{m.yesterday, m.today} {
		var worth []decimal.Decimal
		s.Must(t, s.DB.Select(&worth, `SELECT COALESCE(SUM(l.worth), 0) FROM food_counts c LEFT JOIN food_count_lines l ON l.count_id = c.id
			WHERE c.day = $1 GROUP BY c.id`, day))
		if len(worth) == 1 {
			m.counts[day] = worth[0]
		}
	}
	var on bool
	s.Must(t, s.DB.Get(&on, `SELECT detailed FROM food_settings WHERE id = 1`))
	m.detailedOn = on
	return m
}

type page struct {
	PutOut, FoodSales, Used string
	Counted                 bool
	LeftBefore, LeftAfter   *string
	FoodCost                *string
}

func (m *foodMachine) page(t *rapid.T) page {
	var w page
	m.s.Must(t, m.s.Admin.Do("GET", "/api/v1/x/food/figures?from="+m.today+"&to="+m.today, nil, &w))
	return w
}

func (m *foodMachine) setting(t *rapid.T, key string, v any) {
	var set map[string]any
	m.s.Must(t, m.s.Admin.Do("GET", "/api/v1/x/food/settings", nil, &set))
	set[key] = v
	m.s.Must(t, m.s.Admin.Do("PUT", "/api/v1/x/food/settings", set, nil))
}

func tenths(t *rapid.T, lo, hi int, label string) decimal.Decimal {
	return decimal.New(int64(rapid.IntRange(lo, hi).Draw(t, label)), -1)
}

// buy: a Kitchen buy of one or both items at today's price, straight to the kitchen
// or (Detailed) into the store, paid in full from the drawer.
func (m *foodMachine) buy(t *rapid.T) {
	out := rapid.Bool().Draw(t, "straight to the kitchen")
	var lines []map[string]any
	total := decimal.Zero
	type got struct {
		it        *fItem
		qty, cost decimal.Decimal
	}
	var gots []got
	for _, it := range m.items {
		if len(lines) > 0 && rapid.Bool().Draw(t, "just one") {
			continue
		}
		q, c := tenths(t, 1, 300, "qty"), decimal.NewFromInt(int64(rapid.IntRange(100, 1500).Draw(t, "cost")))
		l := map[string]any{"productId": it.id, "quantity": q.String(), "costPrice": c.String(), "freeQty": "0", "sellingPrice": "0",
			"expiryDate": "", "discount": "0", "discountType": "fixed", "packSize": ""}
		if out {
			l["outOnArrival"] = true
		}
		lines = append(lines, l)
		total = total.Add(q.Mul(c))
		gots = append(gots, got{it, q, c})
	}
	if rapid.IntRange(0, 9).Draw(t, "a buy too big for the drawer") == 0 {
		lines[0]["quantity"] = "9999"
		total = total.Add(decimal.NewFromInt(9999).Sub(gots[0].qty).Mul(gots[0].cost))
		gots[0].qty = decimal.NewFromInt(9999)
	}
	err := m.s.Cashier.Do("POST", fmt.Sprintf("/api/v1/till/suppliers/%d/receive", m.market), map[string]any{"invoiceNo": "", "notes": "",
		"lines": lines, "keepRemainder": false, "deferDrawerKick": true, "discount": "0", "discountType": "fixed",
		"pay": map[string]any{"amount": total.StringFixed(2), "method": "cash", "lockerId": 0}}, nil)
	if total.GreaterThan(m.drawer) {
		var se *ltest.StatusError
		if !errors.As(err, &se) || se.Code >= 500 {
			t.Fatalf("FOOD-8: a buy of %s with %s in the drawer: %v, want a clear refusal", total, m.drawer, err)
		}
		return // refused whole: the checks after this step see nothing moved
	}
	m.s.Must(t, err)
	m.drawer = m.drawer.Sub(total)
	for _, g := range gots {
		if out {
			m.spent = m.spent.Add(g.qty.Mul(g.cost))
		} else {
			g.it.lots = append(g.it.lots, fLot{g.qty, g.cost})
		}
	}
}

// putOut: To the kitchen from the store, oldest lot first (STK-21); more than the store holds is refused.
func (m *foodMachine) putOut(t *rapid.T) {
	it := rapid.SampledFrom(m.items).Draw(t, "item")
	q := tenths(t, 1, 200, "qty")
	err := m.s.Cashier.Do("POST", fmt.Sprintf("/api/v1/till/stock/%d/to-shelf", it.id), map[string]string{"quantity": q.String()}, nil)
	if q.GreaterThan(it.stored()) {
		if err == nil {
			t.Fatalf("FOOD-1: %s put out of %s in the store", q, it.stored())
		}
		return
	}
	m.s.Must(t, err)
	for q.IsPositive() {
		l := &it.lots[0]
		take := decimal.Min(q, l.qty)
		m.spent, q, l.qty = m.spent.Add(take.Mul(l.cost)), q.Sub(take), l.qty.Sub(take)
		if l.qty.IsZero() {
			it.lots = it.lots[1:]
		}
	}
}

// sell: a bill of dishes and maybe a drink, cash.
func (m *foodMachine) sell(t *rapid.T) {
	var items []map[string]any
	total := decimal.Zero
	var mine []*fSold
	for _, d := range []struct {
		key string
		id  int64
	}{{"barotta", m.barotta}, {"kottu", m.kottu}, {"drink", m.drink}} {
		n := rapid.IntRange(0, 4).Draw(t, d.key)
		if n == 0 {
			continue
		}
		items = append(items, map[string]any{"productId": d.id, "quantity": strconv.Itoa(n)})
		total = total.Add(dishPrice[d.key].Mul(decimal.NewFromInt(int64(n))))
		if d.key != "drink" {
			m.sales = m.sales.Add(dishPrice[d.key].Mul(decimal.NewFromInt(int64(n))))
			mine = append(mine, &fSold{item: d.id, price: dishPrice[d.key], left: n})
		}
	}
	if len(items) == 0 {
		return
	}
	var r struct{ ID int64 }
	m.s.Must(t, m.s.Cashier.Do("POST", "/api/v1/till/sales", map[string]any{"saleType": "retail", "discount": "0", "discountType": "fixed",
		"items": items, "payments": []map[string]string{{"method": "cash", "amount": total.String()}}}, &r))
	m.drawer = m.drawer.Add(total)
	for _, p := range mine {
		var line int64
		m.s.Must(t, m.s.DB.Get(&line, `SELECT id FROM sale_items WHERE sale_id = $1 AND product_id = $2`, r.ID, p.item))
		p.item = line
		m.plates = append(m.plates, p)
	}
}

// sendBack: a plate comes back through Returns, cash refunded.
func (m *foodMachine) sendBack(t *rapid.T) {
	var open []*fSold
	for _, p := range m.plates {
		if p.left > 0 {
			open = append(open, p)
		}
	}
	if len(open) == 0 {
		return
	}
	p := rapid.SampledFrom(open).Draw(t, "plate")
	var sale int64
	m.s.Must(t, m.s.DB.Get(&sale, `SELECT sale_id FROM sale_items WHERE id = $1`, p.item))
	m.s.Must(t, m.s.Cashier.Do("POST", fmt.Sprintf("/api/v1/till/sales/%d/return", sale), map[string]any{"lines": []map[string]any{{"saleItemId": p.item, "quantity": "1"}}}, nil))
	p.left--
	m.sales, m.drawer = m.sales.Sub(p.price), m.drawer.Sub(p.price)
}

// count: what's left in the kitchen, yesterday or today, at each item's cost now (a day counted again replaces it).
func (m *foodMachine) count(t *rapid.T) {
	day := rapid.SampledFrom([]string{m.yesterday, m.today}).Draw(t, "day")
	var lines []map[string]any
	worth := decimal.Zero
	for _, it := range m.items {
		q := tenths(t, 0, 100, "left")
		var cost decimal.Decimal
		m.s.Must(t, m.s.DB.Get(&cost, `SELECT cost_price FROM products WHERE id = $1`, it.id))
		lines = append(lines, map[string]any{"productId": it.id, "qty": q.String()})
		worth = worth.Add(q.Mul(cost).Round(2))
	}
	m.s.Must(t, m.s.Admin.Do("POST", "/api/v1/x/food/counts", map[string]any{"day": day, "lines": lines}, nil))
	m.counts[day] = worth
}

// detailed: the switch changes what the owner sees, never the money (FOOD-14).
func (m *foodMachine) detailed(t *rapid.T) {
	m.detailedOn = !m.detailedOn
	m.setting(t, "detailed", m.detailedOn)
}

func (m *foodMachine) check(t *rapid.T) {
	m.s.Audit(t)
	var k struct {
		Ingredients []struct {
			ID    int64
			Stock string
		}
	}
	m.s.Must(t, m.s.Cashier.Do("GET", "/api/v1/x/food/kitchen", nil, &k))
	for _, it := range m.items {
		for _, g := range k.Ingredients {
			if g.ID == it.id && !decimal.RequireFromString(g.Stock).Equal(it.stored()) {
				t.Fatalf("FOOD-1: %s holds %s in the store, the machine %s", it.name, g.Stock, it.stored())
			}
		}
	}
	w := m.page(t)
	// Left before: the latest count by yesterday (yesterday's, else an older one).
	before, hasBefore := m.counts[m.yesterday]
	if !hasBefore && m.prior != nil {
		before, hasBefore = *m.prior, true
	}
	after, counted := m.counts[m.today]
	if !counted {
		after = before
	}
	used := m.spent.Add(before).Sub(after)
	want := fmt.Sprintf("spent %s sales %s used %s counted %v", m.spent.StringFixed(2), m.sales.StringFixed(2), used.StringFixed(2), counted)
	if got := fmt.Sprintf("spent %s sales %s used %s counted %v", w.PutOut, w.FoodSales, w.Used, w.Counted); got != want {
		t.Fatalf("FOOD-2/14/15: the page says %s, the machine %s", got, want)
	}
	if hasBefore != (w.LeftBefore != nil) {
		t.Fatalf("FOOD-15: left before %v, the machine counted yesterday: %v", w.LeftBefore, hasBefore)
	}
	pct := ""
	if m.sales.IsPositive() {
		pct = used.Mul(decimal.NewFromInt(100)).DivRound(m.sales, 1).String()
	}
	if got := deref(w.FoodCost); got != pct && (got == "" || pct == "" || !decimal.RequireFromString(got).Equal(decimal.RequireFromString(pct))) {
		t.Fatalf("FOOD-14: food cost %q, the machine %q", got, pct)
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
