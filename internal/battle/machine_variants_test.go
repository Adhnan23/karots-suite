package battle

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"
)

// Random shop days with a product family (docs/rules/variants.md): the family price
// moves, a variant gets its own price (written straight on it or by a delivery),
// deliveries move the whole family's price, values are added, renamed and
// removed, a variant leaves, variants sell. After every step the auditor runs
// (VAR-1–5, 9 and every stock / money rule) and each variant's price is held to
// the model: its own when it has one, else the family's (VAR-5, 17).
func TestBattleFamilies(t *testing.T) {
	t.Parallel()
	setRapid(t)
	rapid.Check(t, func(rt *rapid.T) {
		m := newFamilyMachine(rt)
		rt.Repeat(map[string]func(*rapid.T){
			"":            m.check,
			"FamilyPrice": m.familyPrice,
			"OwnPrice":    m.ownPrice,
			"Deliver":     m.deliver,
			"Rename":      m.rename,
			"AddValue":    m.addValue,
			"DropValue":   m.dropValue,
			"Leave":       m.leave,
			"Sell":        m.sell,
		})
	})
}

type familyMachine struct {
	s       *shop
	id, sup int64
	price   int64
	name    string
	own     map[int64]int64 // variant → its own price
	n       int
}

type mFamily struct {
	ID     int64
	Levels []struct {
		ID     int64
		Values []struct {
			ID       int64
			ParentID int64
			Text     string
		}
	}
	Variants []struct {
		ProductID    int64
		Name         string
		SellingPrice string
		OwnPrice     bool
		Active       bool
		Stock        string
	}
}

func newFamilyMachine(t *rapid.T) *familyMachine {
	s := newShop(t)
	m := &familyMachine{s: s, price: 1500, name: "Shoe", own: map[int64]int64{}}
	var f mFamily
	s.must(t, s.admin.Do("POST", "/api/v1/admin/families", m.body(map[string]any{"levels": []map[string]any{
		{"name": "Colour", "values": []string{"Black", "White"}},
		{"name": "Size", "values": []string{"40", "41"}, "own": []map[string]any{{"parent": "White", "values": []string{"42"}}}},
	}}), &f))
	m.id = f.ID
	var sup struct{ ID int64 }
	s.must(t, s.admin.Do("POST", "/api/v1/admin/suppliers", map[string]string{"name": "Shoe Co"}, &sup))
	m.sup = sup.ID
	s.open(t, s.till1)
	return m
}

func (m *familyMachine) body(extra map[string]any) map[string]any {
	b := map[string]any{"name": m.name, "categoryId": m.s.cat, "unitId": m.s.unitPcs, "sellingPrice": fmt.Sprint(m.price), "costPrice": "900"}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func (m *familyMachine) get(t *rapid.T) mFamily {
	var f mFamily
	m.s.must(t, m.s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/families/%d", m.id), nil, &f))
	return f
}

func (m *familyMachine) live(t *rapid.T) []int64 {
	var out []int64
	for _, v := range m.get(t).Variants {
		if v.Active {
			out = append(out, v.ProductID)
		}
	}
	return out
}

func (m *familyMachine) check(t *rapid.T) {
	m.s.audit(t)
	for _, v := range m.get(t).Variants {
		want := m.price
		if p, ok := m.own[v.ProductID]; ok {
			want = p
		}
		if v.SellingPrice != fmt.Sprintf("%d.00", want) || v.OwnPrice != (m.own[v.ProductID] != 0) {
			t.Fatalf("VAR-5: %s sells at %s (own %v), want %d", v.Name, v.SellingPrice, v.OwnPrice, want)
		}
	}
}

func (m *familyMachine) familyPrice(t *rapid.T) {
	m.price = rapid.Int64Range(100, 3000).Draw(t, "price")
	m.s.must(t, m.s.admin.Do("PUT", fmt.Sprintf("/api/v1/admin/families/%d", m.id), m.body(nil), nil))
}

// A price written straight on a variant (as Shelf or the product form would) makes it its own.
func (m *familyMachine) ownPrice(t *rapid.T) {
	ids := m.live(t)
	if len(ids) == 0 {
		t.Skip("no variants")
	}
	id := rapid.SampledFrom(ids).Draw(t, "variant")
	p := rapid.Int64Range(100, 3000).Draw(t, "own")
	if p == m.price && m.own[id] == 0 {
		t.Skip("same as the family's")
	}
	m.s.must(t, sqlxExec(t.Context(), m.s.db, fmt.Sprintf(`UPDATE products SET selling_price = %d WHERE id = %d`, p, id)))
	m.own[id] = p
}

// A delivery with a new selling price: for the whole family, or only this one (VAR-17).
func (m *familyMachine) deliver(t *rapid.T) {
	ids := m.live(t)
	if len(ids) == 0 {
		t.Skip("no variants")
	}
	id := rapid.SampledFrom(ids).Draw(t, "variant")
	line := map[string]any{"productId": id, "quantity": fmt.Sprint(rapid.IntRange(1, 5).Draw(t, "qty")), "costPrice": "950"}
	if rapid.Bool().Draw(t, "newPrice") {
		p := rapid.Int64Range(100, 3000).Draw(t, "sell")
		line["sellingPrice"] = fmt.Sprint(p)
		whole := rapid.Bool().Draw(t, "whole")
		switch {
		case m.own[id] != 0:
			m.own[id] = p // its own price just moves
		case whole:
			line["priceFor"] = "family"
			m.price = p
		case p != m.price:
			m.own[id] = p
		}
	}
	m.s.must(t, m.s.admin.Do("POST", "/api/v1/admin/purchases/receive", map[string]any{"supplierId": m.sup, "lines": []map[string]any{line}}, nil))
}

func (m *familyMachine) rename(t *rapid.T) {
	m.n++
	m.name = fmt.Sprintf("Shoe %d", m.n)
	m.s.must(t, m.s.admin.Do("PUT", fmt.Sprintf("/api/v1/admin/families/%d", m.id), m.body(nil), nil))
}

func (m *familyMachine) sizes(t *rapid.T) (int64, []map[string]any) {
	f := m.get(t)
	lvl := f.Levels[len(f.Levels)-1]
	var vals []map[string]any
	for _, v := range lvl.Values {
		if v.ParentID == 0 {
			vals = append(vals, map[string]any{"id": v.ID, "text": v.Text})
		}
	}
	return lvl.ID, vals
}

func (m *familyMachine) addValue(t *rapid.T) {
	lid, vals := m.sizes(t)
	if len(vals) >= 6 {
		t.Skip("enough sizes")
	}
	m.n++
	vals = append(vals, map[string]any{"id": 0, "text": fmt.Sprint(100 + m.n)})
	m.s.must(t, m.s.admin.Do("PUT", fmt.Sprintf("/api/v1/admin/families/%d/levels/%d/values", m.id, lid), map[string]any{"parentId": 0, "values": vals}, nil))
}

// A size removed: its variants leave the family (VAR-13), keeping their price as their own.
func (m *familyMachine) dropValue(t *rapid.T) {
	lid, vals := m.sizes(t)
	if len(vals) < 2 {
		t.Skip("one size left")
	}
	i := rapid.IntRange(0, len(vals)-1).Draw(t, "drop")
	before := map[int64]bool{}
	for _, v := range m.get(t).Variants {
		before[v.ProductID] = true
	}
	m.s.must(t, m.s.admin.Do("PUT", fmt.Sprintf("/api/v1/admin/families/%d/levels/%d/values", m.id, lid), map[string]any{"parentId": 0, "values": append(vals[:i:i], vals[i+1:]...)}, nil))
	for _, v := range m.get(t).Variants {
		delete(before, v.ProductID)
	}
	for id := range before {
		delete(m.own, id) // gone from the family
	}
}

func (m *familyMachine) leave(t *rapid.T) {
	ids := m.live(t)
	if len(ids) < 2 {
		t.Skip("keep one")
	}
	id := rapid.SampledFrom(ids).Draw(t, "variant")
	m.s.must(t, m.s.admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/leave-family", id), nil, nil))
	delete(m.own, id)
}

func (m *familyMachine) sell(t *rapid.T) {
	ids := m.live(t)
	if len(ids) == 0 {
		t.Skip("no variants")
	}
	id := rapid.SampledFrom(ids).Draw(t, "variant")
	m.s.sell(t, m.s.till1, "0", []line{{"productId": id, "quantity": "1", "allowOversell": true}}, cash("5000"))
}

