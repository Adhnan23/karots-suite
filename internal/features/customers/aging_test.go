package customers

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

var now = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

func ago(days int) time.Time { return now.AddDate(0, 0, -days) }

func d(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func stmt(balance string, made time.Time, e ...LedgerEntry) *Statement {
	return &Statement{Customer: Customer{OutstandingBalance: d(balance), CreatedAt: made}, Entries: e}
}

func sale(days int, ref, amt string) LedgerEntry {
	return LedgerEntry{Date: ago(days), Kind: "Credit sale", Ref: ref, Debit: d(amt)}
}

func credit(days int, kind, ref, amt string) LedgerEntry {
	return LedgerEntry{Date: ago(days), Kind: kind, Ref: ref, Credit: d(amt)}
}

func wantAging(t *testing.T, name string, a Aging, days int, buckets ...string) {
	t.Helper()
	if a.Days != days {
		t.Errorf("%s: %d days, want %d", name, a.Days, days)
	}
	for i, b := range buckets {
		if !a.Buckets[i].Equal(d(b)) {
			t.Errorf("%s: bucket %d = %s, want %s", name, i, a.Buckets[i], b)
		}
	}
}

// CUST-18: payments pay the oldest debt first; a return comes off its own bill.
func TestCUST18_Age(t *testing.T) {
	made := ago(400)
	wantAging(t, "paid old bill", Age(stmt("200", made, sale(100, "S1", "300"), credit(50, "Payment", "cash", "300"), sale(0, "S2", "200")), now),
		0, "200", "0", "0", "0")
	wantAging(t, "part paid", Age(stmt("250", made, sale(45, "S1", "300"), sale(0, "S2", "200"), credit(0, "Payment", "cash", "250")), now),
		45, "200", "50", "0", "0")
	// The new bill returned whole: the old one is all that's owed, and it's 100 days old.
	wantAging(t, "return on its bill", Age(stmt("300", made, sale(100, "S1", "300"), sale(5, "S2", "200"), credit(2, "Return", "S2", "200")), now),
		100, "0", "0", "0", "300")
	// The opening is the oldest debt: on the day the customer was made.
	wantAging(t, "opening", Age(stmt("500", ago(70), LedgerEntry{Date: ago(70), Kind: "Opening balance", Debit: d("400")}, sale(10, "S1", "100")), now),
		70, "100", "0", "400", "0")
	// A bounced cheque owes again from its bounce day.
	wantAging(t, "bounced cheque", Age(stmt("300", made, sale(80, "S1", "300"), credit(70, "Payment", "cheque", "300"),
		LedgerEntry{Date: ago(20), Kind: "Cheque bounced", Debit: d("300")}), now), 20, "300", "0", "0", "0")
	// Lines that don't reach the balance: the rest is as old as the oldest line.
	wantAging(t, "short history", Age(stmt("500", made, sale(40, "S1", "100")), now), 40, "0", "500", "0", "0")
	// Boundaries: 30 days is fresh, 31 is not.
	wantAging(t, "30 days", Age(stmt("100", made, sale(30, "S1", "100")), now), 30, "100")
	wantAging(t, "31 days", Age(stmt("100", made, sale(31, "S1", "100")), now), 31, "0", "100")
	if a := Age(stmt("-50", made, credit(1, "Payment", "cash", "50")), now); a.Oldest != nil || !a.Buckets[0].IsZero() {
		t.Errorf("an advance has no age: %+v", a)
	}
}
