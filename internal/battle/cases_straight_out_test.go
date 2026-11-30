package battle

import (
	"context"
	"fmt"
	"testing"
)

// STK-25: a walk-in delivery line of a frozen product marked out on arrival.

type outDay struct {
	s          *shop
	flour, sup int64
}

// outShop: frozen flour with 10 kg in storage, a supplier, Till One open with 10,000.
func outShop(t *testing.T, s *shop) outDay {
	d := outDay{s: s, flour: s.stocked(t, "Flour", s.unitKg, 0, nil), sup: s.supplier(t, "Market", "0112000777")}
	s.addLot(t, d.flour, "10", "180", "")
	s.must(t, sqlxExec(context.Background(), s.db, `UPDATE users SET can_handle_suppliers = true WHERE phone = '0770000002'`))
	s.must(t, s.admin.Do("POST", "/api/v1/admin/stock/freeze", map[string]any{"productIds": []int64{d.flour}}, nil))
	s.must(t, s.till1.Do("POST", "/api/v1/till/drawer/open", map[string]any{"breakdown": map[string]int{"1000": 10}}, nil))
	return d
}

func (d outDay) receive(out bool, product int64) error {
	return d.s.till1.Do("POST", fmt.Sprintf("/api/v1/till/suppliers/%d/receive", d.sup), map[string]any{"discountType": "fixed",
		"lines": []map[string]any{{"productId": product, "quantity": "25", "costPrice": "200", "discountType": "fixed", "outOnArrival": out}},
		"pay":   map[string]string{"amount": "5000", "method": "cash"}}, nil)
}

func (d outDay) storage(t *testing.T) string {
	var q string
	d.s.must(t, d.s.db.GetContext(context.Background(), &q, `SELECT quantity::numeric(14,3)::text FROM stock WHERE product_id = $1`, d.flour))
	return q
}

func TestSTK25_DeliveryStraightOut(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	d := outShop(t, s)
	s.must(t, d.receive(true, d.flour))
	if q := d.storage(t); q != "10.000" {
		t.Errorf("STK-25: storage %s after a delivery straight out, want 10.000", q)
	}
	var mv struct {
		N         int
		Qty, Cost string
	}
	s.must(t, s.db.GetContext(context.Background(), &mv, `SELECT count(*) AS n, COALESCE(sum(quantity), 0)::numeric(14,3)::text AS qty,
		COALESCE(sum(cost), 0)::numeric(14,2)::text AS cost FROM stock_movements WHERE product_id = $1 AND type = 'to_shelf'`, d.flour))
	if mv.N != 1 || mv.Qty != "-25.000" || mv.Cost != "5000.00" {
		t.Errorf("STK-25: to_shelf %+v, want one of -25 worth 5000.00", mv)
	}
	var total string
	s.must(t, s.db.GetContext(context.Background(), &total, `SELECT total::text FROM purchases WHERE supplier_id = $1`, d.sup))
	if total != "5000.00" {
		t.Errorf("STK-25: purchase total %s", total)
	}
	if e := s.expected(t, s.till1); e != "5000.00" {
		t.Errorf("STK-25: drawer %s after paying 5000 from 10000", e)
	}
	s.audit(t)
}

func TestSTK25_RefusedWhenNotFrozen(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	d := outShop(t, s)
	plain := s.stocked(t, "Plain rice", s.unitKg, 0, nil)
	before := s.rows(t)
	if err := d.receive(true, plain); err == nil {
		t.Fatal("STK-25: a product that isn't frozen went straight out")
	}
	var n int
	s.must(t, s.db.GetContext(context.Background(), &n, `SELECT count(*) FROM purchases WHERE supplier_id = $1`, d.sup))
	if n != 0 || s.rows(t) != before || s.expected(t, s.till1) != "10000.00" {
		t.Errorf("STK-25: refused but booked %d purchases / moved money", n)
	}
	s.audit(t)
}

func TestSTK25_PowerCut(t *testing.T) {
	t.Parallel()
	s := newSweepShop(t)
	d := outShop(t, s.shop)
	topUp := func() { // a try that went through paid 5,000 from the till
		s.must(t, s.till1.Do("POST", "/api/v1/till/drawer/deposit", map[string]any{"amount": "5000", "reason": "top up"}, nil))
	}
	s.sweep(t, "delivery straight out", topUp, func() error { return d.receive(true, d.flour) })
}

// FOOD-9: with Food not compiled in, core has no Food route and Finance no Food line.
func TestFOOD9_CoreOnly(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	if err := s.admin.Do("GET", "/api/v1/x/food/settings", nil, nil); err == nil {
		t.Error("FOOD-9: a core-only build answers Food's route")
	}
	var fin struct {
		PluginIncome []struct{ Label string } `json:"pluginIncome"`
	}
	s.must(t, s.admin.Do("GET", "/api/v1/admin/finance", nil, &fin))
	if len(fin.PluginIncome) != 0 {
		t.Errorf("FOOD-9: core-only Finance has plugin lines %+v", fin.PluginIncome)
	}
}
