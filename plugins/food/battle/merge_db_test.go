package battle

import (
	"context"
	"fmt"
	"testing"
)

// FOOD-11 (week later(300): the Apply sweep walks up from later(60)): merging a duplicate ingredient moves Food's rows; a closed review
// holding both becomes one line, its totals unchanged.
func TestFOOD11_ProductMerge(t *testing.T) {
	k := newKitchen(t)
	dup := k.s.Product(t, "Flour dup "+t.Name(), "0", "10", map[string]any{"unitId": 2, "costPrice": "200"})
	k.s.Must(t, k.s.Admin.Do("POST", "/api/v1/admin/stock/freeze", map[string]any{"productIds": []int64{dup}}, nil))
	rotti := k.s.Service(t, "Rotti "+t.Name(), "60")
	k.recipe(t, rotti, dup, "0.08")
	d := k // the duplicate's corner: its flour, rotti
	d.flour, d.barotta = dup, rotti

	k.putOut(t, k.s.Cashier, "0.56")
	d.putOut(t, k.s.Cashier, "0.3")
	a, _ := k.sell(t, 10) // expects 0.5 flour
	b, _ := d.sell(t, 5)  // expects 0.4 dup
	k.intoWeek(t, later(300), a)
	d.intoWeek(t, later(300), b)
	r := k.close(t, "week", later(300))
	if len(r.Lines) != 2 {
		t.Fatalf("review lines %+v", r.Lines)
	}

	k.s.Must(t, k.s.Admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/merge/%d", dup, k.flour), map[string]string{"lotPrice": "follow"}, nil))
	after := k.stored(t, r.ID)
	if after.PutOut != r.PutOut || after.Should != r.Should || after.Gap != r.Gap || after.Profit != r.Profit {
		t.Errorf("FOOD-11: totals moved\n%+v\n%+v", r, after)
	}
	if len(after.Lines) != 1 {
		t.Fatalf("FOOD-11: lines after the merge %+v", after.Lines)
	}
	l := after.Lines[0]
	if l.ProductID != k.flour || l.PutOutQty != "0.86" || l.PutOutWorth != "172.00" || l.ExpectedQty != "0.9" || l.Ratio == nil || *l.Ratio != "0.9556" {
		t.Errorf("FOOD-11: merged line %+v (ratio %v)", l, l.Ratio)
	}
	var first int
	k.s.Must(t, k.s.DB.GetContext(context.Background(), &first, `SELECT count(*) FROM food_recipe_first
		WHERE recipe_id = $1 AND component_id = $2`, rotti, k.flour))
	if first != 1 {
		t.Errorf("FOOD-11: rotti's first value didn't follow the flour (%d rows)", first)
	}
	k.s.Audit(t)
}
