package api

import (
	"fmt"
	"net/http"
	"testing"

	"karots-suite/internal/plugin"
)

func TestShelfGuard(t *testing.T) {
	te := newTestEnv(t)
	oneDevice(t, holdTill) // a shop with Pocket Cashier: the person's till is open on the PC
	fx := te.seedTill(t)
	ph := te.shelfCashier(t, true)
	te.signIn(t, "dev-T", "Counter PC", ph)
	ck := sessionCookie(t, te.shelf("dev-S", http.MethodPost, "/api/v1/auth/login", LoginRequest{Phone: ph, Pin: "1234", App: shelfApp}, nil))
	get := func(path string, shelf bool) int {
		if shelf {
			return te.shelf("dev-S", http.MethodGet, path, nil, ck).Code
		}
		return te.on("dev-S", http.MethodGet, path, nil, ck).Code
	}
	if c := get("/api/v1/admin/units", true); c != http.StatusOK {
		t.Fatalf("Shelf units: %d", c)
	}
	product := fmt.Sprintf("/api/v1/admin/products/%d", fx.plainID)
	if c := get(product, true); c != http.StatusOK {
		t.Fatalf("Shelf product: %d", c)
	}
	for _, p := range []string{"/api/v1/admin/sales", "/api/v1/admin/settings", "/api/v1/admin/users"} {
		if c := get(p, true); c != http.StatusForbidden {
			t.Fatalf("Shelf reached %s: %d", p, c)
		}
	}
	if c := get("/api/v1/admin/suppliers/export", true); c != http.StatusForbidden {
		t.Fatalf("Shelf read every supplier's balance: %d", c)
	}
	// A supplier made from Shelf never starts with money owed.
	name := fmt.Sprintf("T Shelf supplier %d", fx.plainID)
	if r := te.shelf("dev-S", http.MethodPost, "/api/v1/admin/suppliers", map[string]any{"name": name, "openingBalance": "5000"}, ck); r.Code >= 300 {
		t.Fatalf("Shelf supplier: %d %s", r.Code, r.Body)
	}
	var owed string
	te.db.Get(&owed, `SELECT opening_balance::text FROM suppliers WHERE name = $1`, name) //nolint:errcheck
	if owed != "0.00" && owed != "0" {
		t.Fatalf("a Shelf supplier starts owed %q", owed)
	}
	te.db.Exec(`UPDATE users SET can_use_shelf = false WHERE phone = $1`, ph) //nolint:errcheck
	if r := te.shelf("dev-S", http.MethodGet, "/api/v1/admin/units", nil, ck); r.Code != http.StatusForbidden || errCode(r) != "SHELF_NO_ACCESS" {
		t.Fatalf("unticked mid-session: %d %s", r.Code, r.Body)
	}
	admin := te.login(t, devPhone(), "admin")
	if c := te.do(http.MethodGet, "/api/v1/admin/sales", nil, admin).Code; c != http.StatusOK {
		t.Fatalf("admin without the header: %d", c)
	}
}

func TestShelfPluginRoutes(t *testing.T) {
	t.Cleanup(plugin.AllowShelfForTest("GET", "/t/ping"))
	if !shelfAllowed("GET", "/api/v1/x/t/ping") {
		t.Fatal("a plugin's Shelf route isn't allowed")
	}
	if shelfAllowed("GET", "/api/v1/x/t/other") || shelfAllowed("POST", "/api/v1/x/t/ping") {
		t.Fatal("more than the plugin's Shelf route is allowed")
	}
	if !shelfAllowed("PUT", "/api/v1/admin/products/:id") || shelfAllowed("POST", "/api/v1/admin/products/:id/merge/:into") {
		t.Fatal("core list wrong")
	}
}

// VAR-24: Karots Shelf makes and changes families through the back office's routes.
func TestVAR24_ShelfMakesFamilies(t *testing.T) {
	te := newTestEnv(t)
	te.seedTill(t)
	ph := te.shelfCashier(t, true)
	ck := sessionCookie(t, te.shelf("dev-S", http.MethodPost, "/api/v1/auth/login", LoginRequest{Phone: ph, Pin: "1234", App: shelfApp}, nil))
	var cat, unit int64
	te.db.Get(&cat, `SELECT id FROM categories ORDER BY id LIMIT 1`) //nolint:errcheck
	te.db.Get(&unit, `SELECT id FROM units ORDER BY id LIMIT 1`)     //nolint:errcheck
	r := te.shelf("dev-S", http.MethodPost, "/api/v1/admin/families", map[string]any{"name": "T Shelf shirt", "categoryId": cat, "unitId": unit, "sellingPrice": "800",
		"levels": []map[string]any{{"name": "Size", "values": []string{"S", "M"}}}}, ck)
	if r.Code >= 300 {
		t.Fatalf("Shelf New family: %d %s", r.Code, r.Body)
	}
	f := decode[FamilyDetail](t, r)
	for _, c := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/api/v1/admin/families", nil},
		{http.MethodGet, fmt.Sprintf("/api/v1/admin/families/%d", f.ID), nil},
		{http.MethodPut, fmt.Sprintf("/api/v1/admin/families/%d", f.ID), map[string]any{"name": "T Shelf shirts", "categoryId": cat, "unitId": unit, "sellingPrice": "900"}},
		{http.MethodPost, fmt.Sprintf("/api/v1/admin/families/%d/levels", f.ID), map[string]any{"name": "Colour", "value": "Red"}},
		{http.MethodPut, fmt.Sprintf("/api/v1/admin/products/%d/family-own", f.Variants[0].ProductID), map[string]any{"price": true}},
	} {
		if r := te.shelf("dev-S", c.method, c.path, c.body, ck); r.Code >= 300 {
			t.Fatalf("Shelf %s %s: %d %s", c.method, c.path, r.Code, r.Body)
		}
	}
}
