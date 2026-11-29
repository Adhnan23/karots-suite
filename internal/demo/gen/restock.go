package gen

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"time"

	"karots-suite/internal/features/purchases"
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
	return g.deliver(day, "INV", bySup)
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
