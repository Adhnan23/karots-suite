package battle

import (
	"context"
	"strconv"
	"testing"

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
