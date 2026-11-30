package clearance

import (
	"context"
	"testing"
)

// CLR-10: the markdowns offered to customers are exactly the live ones, at the till's figures.
func TestCLR10_OffersAreTheLiveMarkdowns(t *testing.T) {
	st, db, pid := testStore(t, "5")
	ctx := context.Background()
	mine := func() (n int, line string) {
		t.Helper()
		all, err := st.Offers(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range all {
			if len(o.Items) == 1 && o.Items[0].ProductID == pid {
				n++
				line = o.Kind + " " + o.Was.StringFixed(2) + " " + o.Now.StringFixed(2) + " " + o.Save.StringFixed(2) + " " + o.Items[0].Qty.String()
			}
		}
		return n, line
	}
	if n, _ := mine(); n != 0 {
		t.Fatal("offered before any markdown")
	}
	if err := st.Approve(ctx, pid, dec("15"), 1); err != nil {
		t.Fatal(err)
	}
	if n, line := mine(); n != 1 || line != "Clearance 200.00 170.00 30.00 1" {
		t.Fatalf("live markdown offered as %d × %q", n, line)
	}
	mustExec(t, db, nil, `UPDATE stock SET quantity = 0 WHERE product_id = $1`, pid)
	if n, _ := mine(); n != 0 {
		t.Fatal("still offered once sold out")
	}
}
