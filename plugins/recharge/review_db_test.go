package recharge

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"karots-suite/internal/features/cashflow"
	"karots-suite/internal/features/sales"
	"karots-suite/internal/plugin"

	"github.com/jmoiron/sqlx"
)

// RCH-12: a review sale (a phone's, replayed) that takes a float below zero is
// booked and flagged float_short once per device; the same at the till isn't.
func TestRCH12_ReviewSalePastTheFloatIsFlagged(t *testing.T) {
	db := freshDB(t)
	ctx := context.Background()
	db.Exec(`INSERT INTO units (name, abbreviation) VALUES ('Pieces', 'pcs') ON CONFLICT DO NOTHING`) //nolint:errcheck
	var cashier int64
	must(t, db.Get(&cashier, `INSERT INTO users (name, phone, pin_hash, role) VALUES ('Nimal', '0770000002', 'x', 'cashier') RETURNING id`))
	st := NewStore(db)
	p := &Plugin{core: plugin.Core{DB: db, Cashflow: cashflow.NewService(db, sales.NewService(db))}, store: st}
	cid, err := st.CreateCarrier(ctx, "Dialog")
	must(t, err)
	car, _ := st.Carrier(ctx, db, cid)
	dev, err := st.CreateDevice(ctx, DeviceInput{CarrierID: cid, Label: "Shop phone", Reload: true, Opening: d("100")}, cashier)
	must(t, err)

	svc := sales.NewService(db).WithLineHook(func(ctx context.Context, tx *sqlx.Tx, ev sales.TaggedSale) error {
		out := plugin.SaleLines{SaleID: ev.SaleID, ActorID: ev.ActorID, Review: ev.Review}
		for _, l := range ev.Lines {
			out.Lines = append(out.Lines, plugin.SaleLine{ItemID: l.ItemID, ProductID: l.ProductID, Quantity: l.Quantity, Amount: l.Amount, Gross: l.Gross, Data: l.Plugin["recharge"]})
		}
		return p.recordSale(ctx, tx, out)
	})
	line := json.RawMessage(`{"kind":"reload","device":` + strconv.FormatInt(dev, 10) + `,"number":"0771112223"}`)
	sell := func(review bool, amounts ...string) int64 {
		t.Helper()
		in := sales.CreateInput{SaleType: "retail", Review: review}
		total := 0
		for _, a := range amounts {
			in.Items = append(in.Items, sales.ItemInput{ProductID: car.ProductID, Quantity: "1", PriceOverride: a,
				Plugin: map[string]json.RawMessage{"recharge": line}})
			n, _ := strconv.Atoi(a)
			total += n
		}
		in.Payments = []sales.PaymentInput{{Method: "cash", Amount: strconv.Itoa(total)}}
		s, err := svc.Create(ctx, in, cashier)
		must(t, err)
		return s.Sale.ID
	}
	flags := func(sale int64) []string {
		var out []string
		must(t, db.Select(&out, `SELECT kind || ': ' || note FROM sale_flags WHERE sale_id = $1 AND kind = 'float_short'`, sale))
		return out
	}

	if f := flags(sell(true, "60")); len(f) != 0 { // 100 → 40: still covered
		t.Fatalf("RCH-12: a covered review sale was flagged: %v", f)
	}
	// 40 → −20 → −50: two lines on one device, one flag naming its balance after.
	f := flags(sell(true, "60", "30"))
	if len(f) != 1 || !strings.Contains(f[0], "Shop phone") || !strings.Contains(f[0], "-50") {
		t.Fatalf("RCH-12: review sale past the float: flags %v, want one naming Shop phone at -50", f)
	}
	if f := flags(sell(false, "10")); len(f) != 0 { // the till: red float, no flag
		t.Fatalf("RCH-12: a till sale was flagged: %v", f)
	}
}
