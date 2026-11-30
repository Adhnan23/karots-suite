package gen

import (
	"fmt"
	"math"
	"time"

	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

// Food: a kitchen that cooks what the till sells. The dishes are the shop
// floor's services (floors["food"]); here the kitchen items are set up, bought
// each evening at the Market for what the plates took (straight to the kitchen,
// paid from the till), and on Sunday nights the owner counts what's left.

type kitchenItem struct {
	name, unit string
	cost       float64 // the usual market price
	sack       float64 // dry goods come by the sack / tin; 0 = bought every day
}

var kitchenItems = []kitchenItem{
	{"Wheat flour", "kg", 180, 25}, {"Coconut oil", "ltr", 750, 5}, {"Chilli paste", "kg", 900, 2},
	{"Samba rice", "kg", 230, 25}, {"Tea leaves", "kg", 1800, 1}, {"Sugar", "kg", 260, 10}, {"Milk powder", "kg", 1600, 2},
	{"Chicken", "kg", 1200, 0}, {"Eggs", "pcs", 45, 0}, {"Onions", "kg", 300, 0}, {"Leeks", "kg", 400, 0},
	{"Carrots", "kg", 250, 0}, {"Cheese", "kg", 3200, 0},
}

// plateUse is what one plate really takes (the cook's hand; the recipe, if any, is the owner's guess).
var plateUse = func() map[string]map[string]float64 {
	kottu := func(extra map[string]float64) map[string]float64 {
		m := map[string]float64{"Wheat flour": .15, "Onions": .05, "Leeks": .04, "Carrots": .03, "Coconut oil": .03, "Chilli paste": .01}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	return map[string]map[string]float64{
		"Plain barotta":      {"Wheat flour": .08, "Coconut oil": .005},
		"Egg barotta":        {"Wheat flour": .08, "Coconut oil": .008, "Eggs": 1},
		"Chicken kottu":      kottu(map[string]float64{"Chicken": .12, "Eggs": 1}),
		"Egg kottu":          kottu(map[string]float64{"Eggs": 2}),
		"Cheese kottu":       kottu(map[string]float64{"Chicken": .12, "Eggs": 1, "Cheese": .05}),
		"Chicken fried rice": {"Samba rice": .2, "Chicken": .08, "Eggs": 1, "Carrots": .03, "Leeks": .03, "Coconut oil": .03},
		"Tea (cup)":          {"Tea leaves": .004, "Sugar": .02},
		"Kiri tea (cup)":     {"Tea leaves": .004, "Sugar": .02, "Milk powder": .02},
	}
}()

type foodState struct {
	items    map[string]int64
	dishes   map[string]int64
	market   int64
	lastLine int64              // the last sale line the kitchen has cooked for
	left     map[string]float64 // dry goods still in the kitchen
	bought   map[string]float64 // perishables bought since the last count
}

func foodSetup(g *gen) error {
	var cat struct {
		ID int64 `json:"id"`
	}
	if err := g.admin.Do("POST", "/api/v1/admin/categories", map[string]any{"name": "Kitchen", "parentId": nil}, &cat); err != nil {
		return fmt.Errorf("kitchen category: %w", err)
	}
	var ids []int64
	for _, k := range kitchenItems {
		var p struct {
			ID int64 `json:"id"`
		}
		if err := g.admin.Do("POST", "/api/v1/admin/products", map[string]any{"name": k.name, "categoryId": cat.ID, "unitId": g.unitID(k.unit),
			"costPrice": fmt.Sprint(k.cost), "sellingPrice": "0", "wholesalePrice": "0", "reorderAuto": false}, &p); err != nil {
			return fmt.Errorf("kitchen item %s: %w", k.name, err)
		}
		ids = append(ids, p.ID)
	}
	// Kitchen setup: counted by the store, never offered at the till.
	if err := g.admin.Do("POST", "/api/v1/x/food/kitchen/setup", map[string]any{"productIds": ids}, nil); err != nil {
		return fmt.Errorf("kitchen setup: %w", err)
	}
	var sup struct {
		ID int64 `json:"id"`
	}
	if err := g.admin.Do("POST", "/api/v1/admin/suppliers", map[string]any{"name": "Market", "contact": "", "phone": "", "address": "",
		"creditDays": 0, "expiryWarnDays": nil, "openingBalance": "0"}, &sup); err != nil {
		return fmt.Errorf("market: %w", err)
	}
	var set map[string]any
	if err := g.admin.Do("GET", "/api/v1/x/food/settings", nil, &set); err != nil {
		return err
	}
	set["marketSupplierId"] = sup.ID
	if err := g.admin.Do("PUT", "/api/v1/x/food/settings", set, nil); err != nil {
		return fmt.Errorf("food settings: %w", err)
	}
	if err := g.loadFood(); err != nil {
		return err
	}
	// The owner wrote down the best seller's recipe; the rest are name + price.
	if id, ok := g.food.dishes["Chicken kottu"]; ok {
		var comps []map[string]any
		for k, v := range plateUse["Chicken kottu"] {
			comps = append(comps, map[string]any{"productId": g.food.items[k], "amount": fmt.Sprint(v), "mode": "per_unit"})
		}
		if err := g.admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/recipe", id), map[string]any{"components": comps, "costs": []any{}}, nil); err != nil {
			return fmt.Errorf("chicken kottu recipe: %w", err)
		}
	}
	return nil
}

// loadFood finds the kitchen again; a restored past cooks from the start of today.
func (g *gen) loadFood() error {
	f := &foodState{items: map[string]int64{}, dishes: map[string]int64{}, left: map[string]float64{}, bought: map[string]float64{}}
	for _, k := range kitchenItems {
		var id int64
		if err := g.d.DB.GetContext(g.ctx, &id, `SELECT id FROM products WHERE name = $1 AND NOT is_service AND is_active`, k.name); err != nil {
			return fmt.Errorf("kitchen item %s: %w", k.name, err)
		}
		f.items[k.name] = id
	}
	for name := range plateUse {
		var id int64
		if err := g.d.DB.GetContext(g.ctx, &id, `SELECT id FROM products WHERE name = $1 AND is_service`, name); err == nil {
			f.dishes[name] = id
		}
	}
	if err := g.d.DB.GetContext(g.ctx, &f.market, `SELECT COALESCE(market_supplier_id, 0) FROM food_settings WHERE id = 1`); err != nil {
		return err
	}
	if err := g.d.DB.GetContext(g.ctx, &f.lastLine, `SELECT COALESCE(MAX(si.id), 0) FROM sale_items si JOIN sales s ON s.id = si.sale_id
		WHERE s.created_at < $1`, localDay(time.Now())); err != nil {
		return err
	}
	g.food = f
	return nil
}

// foodDaily: in the evening the cook buys at the Market for what today's plates
// took; on Sunday night the owner counts the dear things.
func foodDaily(g *gen, day time.Time, until float64) error {
	if g.food == nil {
		if err := g.loadFood(); err != nil {
			return err
		}
	}
	f := g.food
	ids := make([]int64, 0, len(f.dishes))
	name := map[int64]string{}
	for n, id := range f.dishes {
		ids, name[id] = append(ids, id), n
	}
	var rows []struct {
		ID  int64   `db:"product_id"`
		Qty float64 `db:"qty"`
	}
	if err := g.d.DB.SelectContext(g.ctx, &rows, `SELECT product_id, SUM(quantity)::float8 AS qty FROM sale_items
		WHERE id > $1 AND product_id = ANY($2) GROUP BY 1`, f.lastLine, pq.Array(ids)); err != nil {
		return err
	}
	if err := g.d.DB.GetContext(g.ctx, &f.lastLine, `SELECT COALESCE(MAX(id), 0) FROM sale_items`); err != nil {
		return err
	}
	used := map[string]float64{}
	for _, r := range rows {
		for k, v := range plateUse[name[r.ID]] {
			used[k] += v * r.Qty * (1 + .12*g.r.Float64()) // a little waste
		}
	}
	if until < 19.5 || len(used) == 0 {
		return nil // today: the evening run hasn't happened yet
	}
	var lines []map[string]any
	total := decimal.Zero
	for _, k := range kitchenItems {
		qty := used[k.name]
		if k.sack > 0 {
			f.left[k.name] -= qty
			qty = 0
			for f.left[k.name] < used[k.name]*2 { // running low: another sack
				f.left[k.name] += k.sack
				qty += k.sack
			}
		} else {
			f.bought[k.name] += qty
		}
		if k.unit == "pcs" {
			qty = math.Ceil(qty)
		} else {
			qty = math.Ceil(qty*10) / 10
		}
		if qty <= 0 {
			continue
		}
		cost := decimal.NewFromFloat(math.Round(k.cost * (.92 + .18*g.r.Float64())))
		q := decimal.NewFromFloat(qty)
		total = total.Add(cost.Mul(q))
		lines = append(lines, map[string]any{"productId": f.items[k.name], "quantity": q.String(), "costPrice": cost.String(), "freeQty": "0",
			"sellingPrice": "0", "expiryDate": "", "discount": "0", "discountType": "fixed", "packSize": "", "outOnArrival": true})
	}
	c := g.open[len(g.open)-1]
	if sum, err := g.d.Svc.CashRegister.Summary(g.ctx, c.id); err != nil || sum.Expected.LessThan(total) || len(lines) == 0 {
		return err // a slow day: the cook makes do until tomorrow
	}
	cl, err := g.tillOf(c)
	if err != nil {
		return err
	}
	g.tm.at(at(day, 19.6+g.r.Float64()*.8))
	if err := cl.Do("POST", fmt.Sprintf("/api/v1/till/suppliers/%d/receive", f.market), map[string]any{"invoiceNo": "", "notes": "", "lines": lines,
		"keepRemainder": false, "deferDrawerKick": true, "discount": "0", "discountType": "fixed",
		"pay": map[string]any{"amount": total.StringFixed(2), "method": "cash", "lockerId": 0}}, nil); err != nil {
		return fmt.Errorf("market buy: %w", err)
	}
	// A count's day is a date column with no created_at: the time machine would move
	// one written for yesterday with the batch, so the last count is two days back or more.
	if day.Weekday() != time.Sunday || !day.Before(localDay(time.Now()).AddDate(0, 0, -1)) {
		return nil
	}
	var count []map[string]any
	for _, k := range []string{"Samba rice", "Wheat flour", "Chicken", "Coconut oil", "Cheese", "Milk powder"} {
		left := f.left[k]
		if left == 0 {
			left = f.bought[k] * (.03 + .07*g.r.Float64()) // a little cooked meat and cheese left over
		}
		count = append(count, map[string]any{"productId": f.items[k], "qty": fmt.Sprintf("%.2f", max(left, 0)*(.9+.2*g.r.Float64()))})
	}
	f.bought = map[string]float64{}
	g.tm.at(at(day, 20.55))
	if err := g.admin.Do("POST", "/api/v1/x/food/counts", map[string]any{"day": day.Format(time.DateOnly), "lines": count}, nil); err != nil {
		return fmt.Errorf("count: %w", err)
	}
	return nil
}
