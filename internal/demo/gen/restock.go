package gen

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"time"

	"karots-suite/internal/features/purchases"

	"github.com/shopspring/decimal"
)

// restock orders about two weeks of each product that's running low, from its
// supplier; the first delivery fills the empty shop.
func (g *gen) restock(day time.Time, opening bool) error {
	low := 1.2
	if opening {
		low = math.Inf(1)
	}
	bySup := g.lowLines(low, opening)
	for _, items := range bySup {
		for _, it := range items {
			qty, _ := strconv.ParseFloat(it.Quantity, 64)
			g.stock[it.ProductID] += qty
		}
	}
	return g.deliver(day, "INV", bySup, !opening)
}

// lowLines is, per supplier, each product with under `low` weeks of stock,
// topped up to about two weeks (three for the empty shop's first delivery).
func (g *gen) lowLines(low float64, opening bool) map[int][]purchases.ItemInput {
	bySup := map[int][]purchases.ItemInput{}
	for i, it := range g.s.items {
		if _, loose := g.s.bagFor(i); loose || it.service {
			continue // services hold no stock; loose rice comes out of the bags
		}
		week, have := g.weekly(it)+it.use, g.stock[it.id]
		for _, c := range g.s.convs {
			if c.from == i { // a bag: enough for its loose bin too
				to := g.s.items[c.to]
				week += g.weekly(to) / c.ratio
				have += g.stock[to.id] / c.ratio
			}
		}
		want := week * 2.2
		if opening {
			want = week * 3
		}
		if have > week*low {
			continue
		}
		qty := math.Ceil(want - have)
		if qty <= 0 {
			continue
		}
		bySup[it.supplier] = append(bySup[it.supplier], purchases.ItemInput{
			ProductID: it.id, Quantity: fmt.Sprint(qty), CostPrice: it.cost.String(), SellingPrice: it.price.String(),
			ExpiryDate: g.shelfLife(it),
		})
	}
	return bySup
}

// orders places next Monday's orders: each supplier's products under two
// weeks of stock, waiting to come in — Purchases opens on them.
func (g *gen) orders(day time.Time, hour float64) error {
	next := day.AddDate(0, 0, (8-int(day.Weekday()))%7)
	if next.Equal(day) {
		next = next.AddDate(0, 0, 7)
	}
	bySup := g.lowLines(2, false)
	for _, sup := range slices.Sorted(maps.Keys(bySup)) {
		lines := make([]map[string]any, 0, len(bySup[sup]))
		for _, it := range bySup[sup] {
			lines = append(lines, map[string]any{"productId": it.ProductID, "quantity": it.Quantity, "costPrice": it.CostPrice,
				"sellingPrice": it.SellingPrice, "discountType": "fixed"})
		}
		g.tm.at(at(day, hour))
		if err := g.admin.Do("POST", "/api/v1/admin/purchases", map[string]any{"supplierId": g.s.suppliers[sup],
			"expectedDate": next.Format(time.DateOnly), "discountType": "fixed", "lines": lines}, nil); err != nil {
			return fmt.Errorf("order: %w", err)
		}
	}
	return nil
}

// deliver brings each supplier's lines in at 07:30, the way shops do it: most
// come against an order placed on Saturday (now and then a line comes short
// and the rest is dropped), the rest the rep simply drops off — received with
// no order. The empty shop's first delivery is always a walk-in.
func (g *gen) deliver(day time.Time, prefix string, bySup map[int][]purchases.ItemInput, mayOrder bool) error {
	for _, sup := range slices.Sorted(maps.Keys(bySup)) { // a fixed order: returns pick from these
		items := bySup[sup]
		inv := fmt.Sprintf("%s-%d%03d", prefix, day.YearDay(), sup)
		var id int64
		var total decimal.Decimal
		var err error
		if mayOrder && g.r.IntN(3) > 0 {
			id, total, err = g.ordered(day, sup, inv, items)
		} else {
			g.tm.at(at(day, 7.5))
			var pd *purchases.Detail
			pd, err = purchases.NewService(g.d.DB).Create(g.ctx, purchases.CreateInput{
				SupplierID: g.s.suppliers[sup], InvoiceNo: &inv, Items: items,
			}, g.s.owner.id)
			if pd != nil {
				id, total = pd.Purchase.ID, pd.Purchase.Total
			}
		}
		if err != nil {
			return fmt.Errorf("delivery: %w", err)
		}
		g.owed[sup] = append(g.owed[sup], due{day, total})
		g.deliveries = append(g.deliveries, delivery{id, sup, day})
		for len(g.deliveries) > 0 && day.Sub(g.deliveries[0].day) > 75*24*time.Hour { // about two and a half months of drops
			g.deliveries = g.deliveries[1:]
		}
	}
	return nil
}

// ordered places the order on the Saturday before (due Monday) and receives
// it at 07:30; one delivery in six comes a line short.
func (g *gen) ordered(day time.Time, sup int, inv string, items []purchases.ItemInput) (int64, decimal.Decimal, error) {
	g.tm.at(at(day, 7.4)) // the batch's first mark is never the Saturday before
	lines := make([]map[string]any, 0, len(items))
	for _, it := range items {
		lines = append(lines, map[string]any{"productId": it.ProductID, "quantity": it.Quantity, "costPrice": it.CostPrice,
			"sellingPrice": it.SellingPrice, "discountType": "fixed"})
	}
	// Dates are written as if today and moved with the order: Saturday + 2 = Monday.
	g.tm.at(at(day.AddDate(0, 0, -2), 16+g.r.Float64()))
	var po struct{ ID int64 }
	if err := g.admin.Do("POST", "/api/v1/admin/purchases", map[string]any{"supplierId": g.s.suppliers[sup],
		"expectedDate": time.Now().AddDate(0, 0, 2).Format(time.DateOnly), "discountType": "fixed", "lines": lines}, &po); err != nil {
		return 0, decimal.Zero, fmt.Errorf("order: %w", err)
	}
	short := -1
	if len(items) > 1 && g.r.IntN(6) == 0 {
		short = g.r.IntN(len(items))
	}
	for i, it := range items {
		lines[i]["ordered"], lines[i]["expiryDate"] = it.Quantity, it.ExpiryDate
		if i == short {
			q, _ := strconv.ParseFloat(it.Quantity, 64)
			got := math.Floor(q / 2)
			lines[i]["quantity"] = fmt.Sprint(got)
			g.stock[it.ProductID] -= q - got
		}
	}
	g.tm.at(at(day, 7.5))
	var res struct{ Total string }
	if err := g.admin.Do("POST", fmt.Sprintf("/api/v1/admin/purchases/%d/receive", po.ID), map[string]any{"supplierId": g.s.suppliers[sup],
		"invoiceNo": inv, "discountType": "fixed", "lines": lines}, &res); err != nil {
		return 0, decimal.Zero, fmt.Errorf("receive order: %w", err)
	}
	total, err := decimal.NewFromString(res.Total)
	return po.ID, total, err
}
