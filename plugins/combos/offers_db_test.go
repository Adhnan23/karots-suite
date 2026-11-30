package combos

import (
	"context"
	"strings"
	"testing"
)

// CMB-11: the offers are exactly the combos the till can ring now, with CMB-3's figures.
func TestCMB11_OffersAreTheTillsCombos(t *testing.T) {
	s, db, tag := testStore(t)
	ctx := context.Background()
	tea, bun := product(t, db, "100", "10", false, true), product(t, db, "60", "10", false, true)
	off := product(t, db, "50", "10", false, false)
	mk := func(in Input) int64 {
		t.Helper()
		id, err := s.Create(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	set := mk(input("Tea + Bun "+tag, "price", "130", ItemInput{tea, d("1")}, ItemInput{bun, d("1")}))
	pct := mk(input("Tea x3 "+tag, "percent", "10", ItemInput{tea, d("3")}))
	rs := mk(input("Bun x2 "+tag, "fixed", "20", ItemInput{bun, d("2")}))
	late := input("Later "+tag, "fixed", "5", ItemInput{tea, d("2")})
	late.StartsOn = "2999-01-01"
	mk(late)
	mk(input("Dead member "+tag, "fixed", "5", ItemInput{tea, d("1")}, ItemInput{bun, d("1")}))
	if _, err := db.Exec(`UPDATE combo_items SET product_id = $1 WHERE combo_id = (SELECT id FROM combos WHERE name = $2) AND product_id = $3`,
		off, "Dead member "+tag, bun); err != nil {
		t.Fatal(err)
	}

	all, err := offers(s)(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, o := range all {
		if strings.Contains(o.Title, tag) {
			got[o.Key] = o.Kind + " " + o.Was.StringFixed(2) + " " + o.Now.StringFixed(2) + " " + o.Save.StringFixed(2)
			if o.Key == key(set) && (len(o.Items) != 2 || o.Items[0].ProductID != tea || !o.Items[1].Qty.Equal(d("1"))) {
				t.Errorf("set items %+v", o.Items)
			}
		}
	}
	want := map[string]string{
		key(set): "Deal 160.00 130.00 30.00",
		key(pct): "Deal 300.00 270.00 30.00",
		key(rs):  "Deal 120.00 100.00 20.00",
	}
	if len(got) != len(want) {
		t.Fatalf("offers %v, want %v (not yet on, a disabled member: left out)", got, want)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: %q, want %q", k, got[k], w)
		}
	}
}
