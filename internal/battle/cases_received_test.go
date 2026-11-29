package battle

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"karots-suite/internal/datetime"
)

// PUR-15: an order placed three days ago and received today is a bill of
// today — on the Received list, the Purchases report, the supplier's
// statement and their dues — while the order keeps the day it was placed.
func TestPUR15_BillDatedWhenReceived(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	sup := s.newSup(t, "Late Rep Ltd", "")
	var o struct{ ID int64 }
	s.must(t, s.admin.Do("POST", "/api/v1/admin/purchases", map[string]any{"supplierId": sup, "lines": []sl{
		{"productId": s.prod["plain"], "quantity": "4", "costPrice": "50"}}}, &o))
	s.must(t, sqlxExec(t.Context(), s.db, fmt.Sprintf(`UPDATE purchases SET created_at = created_at - interval '3 days' WHERE id = %d`, o.ID)))
	s.must(t, s.admin.Do("POST", fmt.Sprintf("/api/v1/admin/purchases/%d/receive", o.ID), map[string]any{"supplierId": sup,
		"lines": []sl{{"productId": s.prod["plain"], "ordered": "4", "quantity": "4", "costPrice": "50"}}}, nil))
	today := time.Now().In(datetime.Location).Format(time.DateOnly)
	day := func(iso string) string {
		ts, err := time.Parse(time.RFC3339, iso)
		if err != nil {
			return iso
		}
		return ts.In(datetime.Location).Format(time.DateOnly)
	}

	var list struct {
		Items []struct {
			ID   int64
			Date string
		}
	}
	s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/purchases?tab=received&supplier=%d", sup), nil, &list))
	if len(list.Items) != 1 || day(list.Items[0].Date) != today {
		t.Errorf("PUR-15 Received list %+v, want the bill dated %s", list.Items, today)
	}
	var rep struct{ Rows []struct{ ID int64 } }
	s.must(t, s.admin.Do("GET", "/api/v1/admin/reports/purchases?from="+today+"&to="+today, nil, &rep))
	found := false
	for _, r := range rep.Rows {
		found = found || r.ID == o.ID
	}
	if !found {
		t.Error("PUR-15 the Purchases report for today misses the bill received today")
	}
	var st struct{ Lines []struct{ Date, Kind string } }
	s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/suppliers/%d/statement", sup), nil, &st))
	for _, l := range st.Lines {
		if strings.Contains(strings.ToLower(l.Kind), "deliver") || strings.Contains(strings.ToLower(l.Kind), "bill") || strings.Contains(strings.ToLower(l.Kind), "purchase") {
			if day(l.Date) != today {
				t.Errorf("PUR-15 statement line %+v, want dated %s", l, today)
			}
		}
	}
	var dues struct {
		Rows []struct {
			ID      int64
			AgeDays int
		}
	}
	s.must(t, s.admin.Do("GET", "/api/v1/admin/reports/supplier-dues", nil, &dues))
	for _, r := range dues.Rows {
		if r.ID == sup && r.AgeDays != 0 {
			t.Errorf("PUR-15 supplier dues age %d days, want 0 (received today)", r.AgeDays)
		}
	}
}
