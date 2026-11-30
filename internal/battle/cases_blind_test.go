package battle

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"karots-suite/internal/api"
	"karots-suite/internal/ledgercheck/ltest"
)

// Blind close cases (docs/rules/money.md DRAW-21–23).

// blind sets a user's Blind close tick through the Users screen's route.
func (s *shop) blind(t ltest.T, phone string, on bool) {
	var u struct {
		ID   int64
		Name string
		Role string
	}
	s.must(t, s.db.GetContext(context.Background(), &u, `SELECT id, name, role FROM users WHERE phone = $1`, phone))
	s.must(t, s.admin.Do("PUT", "/api/v1/admin/users/"+strconv.FormatInt(u.ID, 10), map[string]any{"name": u.Name, "phone": phone,
		"role": u.Role, "canManageCredit": true, "canSeeCost": true, "blindClose": on}, nil))
}

func blindFlag(t ltest.T, s *shop, c *client) bool {
	var me struct{ Flags struct{ BlindClose bool } }
	s.must(t, c.Do("GET", "/api/v1/me", nil, &me))
	return me.Flags.BlindClose
}

// DRAW-21: the tick reaches /me for a cashier only; an admin is never blind.
func TestDRAW21_BlindFlagOnMe(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	if blindFlag(t, s, s.till1) {
		t.Fatal("DRAW-21: unticked cashier is blind")
	}
	s.blind(t, "0770000002", true)
	if !blindFlag(t, s, s.till1) {
		t.Error("DRAW-21: ticked cashier isn't blind on /me")
	}
	s.blind(t, "0770000001", true)
	if blindFlag(t, s, s.admin) {
		t.Error("DRAW-21: an admin with the tick is blind")
	}
	s.blind(t, "0770000002", false)
	if blindFlag(t, s, s.till1) {
		t.Error("DRAW-21: unticked again but still blind")
	}
}

// drawerFigures is the till's drawer state as a blind cashier's screen gets it.
type drawerFigures struct {
	Summary struct{ CashSales, PayIns, Withdrawals, Expected string }
}

// blindDay: Till One, ticked blind, opens with 1000 and sells 200 in cash.
func blindDay(t *testing.T) *shop {
	s := newShop(t)
	s.blind(t, "0770000002", true)
	s.must(t, s.till1.Do("POST", "/api/v1/till/drawer/open", map[string]any{"breakdown": map[string]int{"1000": 1}}, nil))
	s.sell(t, s.till1, "0", []line{{"productId": s.prod["plain"], "quantity": "2"}}, cash("200"))
	return s
}

func (s *shop) openSession(t *testing.T, phone string) int64 {
	var id int64
	s.must(t, s.db.GetContext(context.Background(), &id, `SELECT r.id FROM cash_register r JOIN users u ON u.id = r.user_id
		WHERE u.phone = $1 ORDER BY r.id DESC LIMIT 1`, phone))
	return id
}

// DRAW-21: the drawer state carries no figure a blind cashier could add up; admin's Tills still shows it.
func TestDRAW21_BlindDrawerHidesExpected(t *testing.T) {
	t.Parallel()
	s := blindDay(t)
	var d drawerFigures
	s.must(t, s.till1.Do("GET", "/api/v1/till/drawer", nil, &d))
	if d.Summary != (drawerFigures{}).Summary {
		t.Errorf("DRAW-21: blind drawer sent %+v", d.Summary)
	}
	var row struct{ Session struct{ Expected string } }
	s.must(t, s.admin.Do("GET", "/api/v1/admin/tills/"+strconv.FormatInt(s.openSession(t, "0770000002"), 10), nil, &row))
	if row.Session.Expected != "1200.00" {
		t.Errorf("DRAW-22: admin's Tills expected = %q, want 1200.00", row.Session.Expected)
	}
	var seen drawerFigures // an unticked cashier still sees theirs
	s.open(t, s.till2)
	s.must(t, s.till2.Do("GET", "/api/v1/till/drawer", nil, &seen))
	if seen.Summary.Expected != "5000.00" {
		t.Errorf("unticked cashier's expected = %q", seen.Summary.Expected)
	}
}

type closeFigures struct{ CashSales, ExpectedCash, Difference, Counted string }

func blindClose(t *testing.T, s *shop) (closeFigures, int64) {
	sess := s.openSession(t, "0770000002")
	var out closeFigures
	s.must(t, s.till1.Do("POST", "/api/v1/till/drawer/close", map[string]any{"breakdown": map[string]int{"1000": 1, "100": 1, "50": 1}}, &out))
	return out, sess
}

func (s *shop) storedClose(t *testing.T, sess int64) (string, string) {
	var got struct{ Expected, Diff string }
	s.must(t, s.db.GetContext(context.Background(), &got, `SELECT expected_cash::text AS expected, difference::text AS diff FROM cash_register WHERE id = $1`, sess))
	return got.Expected, got.Diff
}

// DRAW-22: a blind close stores the same figures as any close; the answer names none.
func TestDRAW22_BlindCloseStoresSame(t *testing.T) {
	t.Parallel()
	s := blindDay(t)
	out, sess := blindClose(t, s)
	if out.ExpectedCash != "" || out.CashSales != "" || out.Difference != "" || out.Counted != "1150.00" {
		t.Errorf("DRAW-22: blind close answered %+v", out)
	}
	if e, d := s.storedClose(t, sess); e != "1200.00" || d != "-50.00" {
		t.Errorf("DRAW-22: stored expected %s difference %s, want 1200.00 / -50.00", e, d)
	}
	s.audit(t)
}

// DRAW-22: with the shop's switch on, the blind cashier is told over / short after the count — still no expected.
func TestDRAW22_ShowDifferenceSetting(t *testing.T) {
	t.Parallel()
	s := blindDay(t)
	var page struct{ Settings map[string]any }
	s.must(t, s.admin.Do("GET", "/api/v1/admin/settings", nil, &page))
	page.Settings["blindShowDifference"] = true
	s.must(t, s.admin.Do("PUT", "/api/v1/admin/settings", page.Settings, nil))
	out, _ := blindClose(t, s)
	if out.Difference != "-50.00" || out.ExpectedCash != "" || out.CashSales != "" {
		t.Errorf("DRAW-22: with the switch on, blind close answered %+v", out)
	}
	s.audit(t)
}

// DRAW-22: Close for them — the admin sees every figure of a blind cashier's till.
func TestDRAW22_CloseForThemAdminSees(t *testing.T) {
	t.Parallel()
	s := blindDay(t)
	sess := s.openSession(t, "0770000002")
	var out closeFigures
	s.must(t, s.admin.Do("POST", "/api/v1/admin/tills/"+strconv.FormatInt(sess, 10)+"/close",
		map[string]any{"breakdown": map[string]int{"1000": 1, "100": 1, "50": 1}}, &out))
	if out.ExpectedCash != "1200.00" || out.CashSales != "200.00" || out.Difference != "-50.00" {
		t.Errorf("DRAW-22: Close for them answered the admin %+v", out)
	}
	var z struct{ ExpectedCash, Difference string }
	s.must(t, s.admin.Do("GET", "/api/v1/till/z/"+strconv.FormatInt(sess, 10), nil, &z))
	if z.ExpectedCash != "1200.00" || z.Difference != "-50.00" {
		t.Errorf("DRAW-22: admin's Z of a blind till %+v", z)
	}
	s.audit(t)
}

// DRAW-21: the cashier's own X / Z read and the phones' till copy carry no expected cash.
func TestDRAW21_ZReadAndCopyHidden(t *testing.T) {
	t.Parallel()
	s := blindDay(t)
	s.must(t, s.till1.Do("POST", "/api/v1/till/drawer/withdraw", map[string]any{"amount": "100", "reason": "x"}, nil))
	sess := s.openSession(t, "0770000002")
	cp, err := api.BuildTillCopy(context.Background(), s.db)
	s.must(t, err)
	for _, cs := range cp.Sessions {
		if cs.ID == sess && cs.Expected != "" {
			t.Errorf("DRAW-21: till copy carries a blind cashier's expected %q", cs.Expected)
		}
	}
	var blindPerson bool
	for _, p := range cp.People {
		blindPerson = blindPerson || (p.Phone == "0770000002" && p.BlindClose)
	}
	if !blindPerson {
		t.Error("DRAW-21: the till copy doesn't tell the phone this cashier is blind")
	}
	check := func(when string) {
		var z api.ZReport
		s.must(t, s.till1.Do("GET", "/api/v1/till/z/"+strconv.FormatInt(sess, 10), nil, &z))
		if z.ExpectedCash != "" || z.Difference != "" || z.Gross != "" || z.Net != "" {
			t.Errorf("DRAW-21 %s: Z sent expected %q difference %q gross %q net %q", when, z.ExpectedCash, z.Difference, z.Gross, z.Net)
		}
		for _, m := range z.ByMethod {
			if m.Method == "cash" && m.Amount != "" {
				t.Errorf("DRAW-21 %s: Z sent cash sales %s", when, m.Amount)
			}
		}
		for _, m := range z.Moves {
			if m.Type != "opening" && m.Type != "closing" && m.Amount != "" {
				t.Errorf("DRAW-21 %s: Z sent a %s of %s", when, m.Type, m.Amount)
			}
		}
		if z.OpeningCash != "1000.00" {
			t.Errorf("DRAW-21 %s: the cashier's own opening count is hidden (%q)", when, z.OpeningCash)
		}
	}
	check("open")
	blindClose(t, s)
	check("closed")
}

// DRAW-23: a refusal for want of cash names no amount to a blind cashier; others still see it.
func TestDRAW23_BlindRefusalNamesNoAmount(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.blind(t, "0770000002", true)
	s.must(t, sqlxExec(context.Background(), s.db, `UPDATE users SET can_handle_suppliers = true WHERE role = 'cashier'`))
	for _, c := range []*client{s.till1, s.till2} {
		s.must(t, c.Do("POST", "/api/v1/till/drawer/open", map[string]any{"breakdown": map[string]int{"1000": 1}}, nil))
	}
	type call struct {
		what string
		do   func(c *client) error
	}
	for _, k := range []call{
		{"withdraw", func(c *client) error {
			return c.Do("POST", "/api/v1/till/drawer/withdraw", map[string]any{"amount": "5000", "reason": "x"}, nil)
		}},
		{"expense", func(c *client) error {
			return c.Do("POST", "/api/v1/till/expenses", map[string]any{"category": "Tea", "amount": "5000"}, nil)
		}},
	} {
		err := k.do(s.till1)
		if err == nil || !strings.Contains(err.Error(), `"code":"TILL_SHORT","message":"the till hasn't enough cash for this"`) {
			t.Errorf("DRAW-23 %s: blind cashier got %v", k.what, err)
		}
		err = k.do(s.till2)
		if err == nil || !strings.Contains(err.Error(), "1,000.00") || !strings.Contains(err.Error(), "TILL_SHORT") {
			t.Errorf("DRAW-23 %s: unticked cashier got %v", k.what, err)
		}
	}
	s.audit(t)
}
