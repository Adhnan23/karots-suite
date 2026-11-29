package battle

import (
	"fmt"
	"testing"
)

// dueRow is one Customer dues row as the API sends it.
type dueRow struct {
	ID      int64
	Balance string
	Oldest  string
	AgeDays int
	Overdue bool
}

type duesBody struct {
	Total   string
	Buckets [4]string
	Rows    []dueRow
}

func (s *shop) dues(t *testing.T) duesBody {
	var d duesBody
	s.must(t, s.admin.Do("GET", "/api/v1/admin/reports/customer-dues", nil, &d))
	return d
}

func (d duesBody) row(id int64) (dueRow, bool) {
	for _, r := range d.Rows {
		if r.ID == id {
			return r, true
		}
	}
	return dueRow{}, false
}

// backdate moves a sale `days` back in time.
func (s *shop) backdate(t *testing.T, sale int64, days int) {
	s.must(t, sqlxExec(t.Context(), s.db, fmt.Sprintf(`UPDATE sales SET created_at = created_at - interval '%d days' WHERE id = %d`, days, sale)))
}

// CUST-18: a customer who paid their old bill is aged by what they owe now,
// never by their first credit sale.
func TestCUST18_PaidOldBillNotAged(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.open(t, s.till1)
	id := s.newCustomer(t, "0712000181", "100000", "")
	old, err := s.onAccount(t, id, 3, "0", nil)
	s.must(t, err)
	s.backdate(t, old.ID, 100)
	s.payCash(t, id, "300")
	_, err = s.onAccount(t, id, 2, "0", nil)
	s.must(t, err)
	r, ok := s.dues(t).row(id)
	if !ok || r.Balance != "200.00" || r.AgeDays != 0 {
		t.Errorf("CUST-18 %+v, want 200.00 owed, 0 days old (the old bill is paid)", r)
	}
}

// CUST-18: a part payment pays the oldest bill first, so what is left of it
// keeps its age.
func TestCUST18_PartPaymentOldestFirst(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.open(t, s.till1)
	id := s.newCustomer(t, "0712000182", "100000", "")
	old, err := s.onAccount(t, id, 3, "0", nil)
	s.must(t, err)
	s.backdate(t, old.ID, 45)
	_, err = s.onAccount(t, id, 2, "0", nil)
	s.must(t, err)
	s.payCash(t, id, "250") // old bill 300 → 50 left
	r, _ := s.dues(t).row(id)
	if r.Balance != "250.00" || r.AgeDays != 45 {
		t.Errorf("CUST-18 %+v, want 250.00 owed, 45 days old (50 of the old bill left)", r)
	}
}

// RPT-20: the buckets split a balance by the age of the bills still unpaid in it.
func TestRPT20_BucketsByBillAge(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.open(t, s.till1)
	id := s.newCustomer(t, "0712000201", "100000", "")
	old, err := s.onAccount(t, id, 3, "0", nil)
	s.must(t, err)
	s.backdate(t, old.ID, 100)
	_, err = s.onAccount(t, id, 2, "0", nil)
	s.must(t, err)
	d := s.dues(t)
	if d.Buckets[0] != "200.00" || d.Buckets[3] != "300.00" {
		t.Errorf("RPT-20 buckets %v, want 200.00 fresh and 300.00 over 90 days", d.Buckets)
	}
}
