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

// CUST-19: overdue past the shop's days (30 at first), or the customer's own;
// 0 = never. The dues list, the dashboard and the customer's page agree.
func TestCUST19_OverdueDays(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.open(t, s.till1)
	late, own := s.newCustomer(t, "0712000191", "100000", ""), s.newCustomer(t, "0712000192", "100000", "")
	for _, id := range []int64{late, own} {
		r, err := s.onAccount(t, id, 3, "0", nil)
		s.must(t, err)
		s.backdate(t, r.ID, 45)
	}
	s.must(t, s.admin.Do("PUT", fmt.Sprintf("/api/v1/admin/customers/%d", own), map[string]any{"name": "Customer 0712000192",
		"phone": "0712000192", "creditLimit": "100000", "overdueDays": 60}, nil))
	check := func(when string, wantLate, wantOwn bool) {
		t.Helper()
		d := s.dues(t)
		l, _ := d.row(late)
		o, _ := d.row(own)
		if l.Overdue != wantLate || o.Overdue != wantOwn {
			t.Errorf("CUST-19 %s: dues overdue %v / %v, want %v / %v", when, l.Overdue, o.Overdue, wantLate, wantOwn)
		}
		var page struct {
			Overdue      bool
			OverdueAfter int
			AgeDays      int
		}
		s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/customers/%d", late), nil, &page))
		if page.Overdue != wantLate || page.AgeDays != 45 {
			t.Errorf("CUST-19 %s: customer page %+v, want overdue %v at 45 days", when, page, wantLate)
		}
		var dash struct{ Attention struct{ Overdue int } }
		s.must(t, s.admin.Do("GET", "/api/v1/admin/dashboard", nil, &dash))
		if n := map[bool]int{true: 1}[wantLate] + map[bool]int{true: 1}[wantOwn]; dash.Attention.Overdue != n {
			t.Errorf("CUST-19 %s: dashboard overdue %d, want %d", when, dash.Attention.Overdue, n)
		}
	}
	check("shop's 30 days", true, false)
	s.must(t, sqlxExec(t.Context(), s.db, `UPDATE settings SET customer_overdue_days = 0`))
	check("shop's 0 = never", false, false)
}
