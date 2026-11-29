package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// LBL-5: a Weigh & print session reaches only its label routes, is never a
// device under one person, one device, and a deactivated person can't sign in.
func TestLBL5_WeighSession(t *testing.T) {
	te := newTestEnv(t)
	oneDevice(t, holdTill) // the person's till is open on the PC: they must stay there
	fx := te.seedTill(t)
	for _, seller := range []bool{true, false} { // a sales person (sends to the cashier), a cashier
		t.Run(fmt.Sprintf("sales person %v", seller), func(t *testing.T) {
			ph := devPhone()
			id := te.seedUser(t, ph, "cashier")
			te.db.MustExec(`UPDATE users SET sends_to_cashier = $1 WHERE id = $2`, seller, id)
			pc := te.signIn(t, "dev-PC", "Counter PC", ph)
			r := te.on("dev-W", http.MethodPost, "/api/v1/auth/login", LoginRequest{Phone: ph, Pin: "1234", App: weighApp}, nil)
			if r.Code != http.StatusOK {
				t.Fatalf("weigh sign-in: %d %s", r.Code, r.Body)
			}
			w := sessionCookie(t, r)
			code := fmt.Sprintf("98%06d000000001250", fx.plainID)
			label := LabelRequest{ProductID: fx.plainID, Code: code, Format: "CODE128", Top: "Rice", Bottom: "1.250 kg", Count: 1, Size: "50x25"}
			for _, p := range []string{"/api/v1/till/config", fmt.Sprintf("/api/v1/till/products/%d", fx.plainID), fmt.Sprintf("/api/v1/till/products/%d/lots", fx.plainID),
				fmt.Sprintf("/api/v1/till/products/%d/label-fields", fx.plainID), "/api/v1/till/products?q=a"} {
				if r := te.on("dev-W", http.MethodGet, p, nil, w); r.Code != http.StatusOK {
					t.Fatalf("weigh GET %s: %d %s", p, r.Code, r.Body)
				}
			}
			if r := te.on("dev-W", http.MethodPost, "/api/v1/till/labels/preview", label, w); r.Code != http.StatusOK {
				t.Fatalf("weigh preview: %d %s", r.Code, r.Body)
			}
			if r := te.on("dev-W", http.MethodPost, "/api/v1/till/labels", label, w); r.Code == http.StatusForbidden || r.Code == http.StatusUnauthorized {
				t.Fatalf("weigh print refused: %d %s", r.Code, r.Body)
			}
			for _, c := range []struct{ method, path string }{
				{http.MethodPost, "/api/v1/till/sales"}, {http.MethodPost, "/api/v1/till/drawer/open"}, {http.MethodPost, "/api/v1/till/held"},
				{http.MethodPost, "/api/v1/admin/stock/adjust"}, {http.MethodGet, "/api/v1/admin/products"}, {http.MethodGet, "/api/v1/till/customers"},
			} {
				r := te.on("dev-W", c.method, c.path, map[string]any{}, w)
				// A sign-in answer, so a till whose cookie became a weigh session asks to sign in (never stuck).
				if r.Code != http.StatusUnauthorized || errCode(r) != "UNAUTHORIZED" || errMsg(r) != "Weigh & print can't do that — sign in again" {
					t.Fatalf("weigh reached %s %s: %d %s", c.method, c.path, r.Code, r.Body)
				}
			}
			// The PC till is still theirs.
			if r := te.on("dev-PC", http.MethodGet, "/api/v1/till/config", nil, pc); r.Code != http.StatusOK {
				t.Fatalf("the PC till was thrown off: %d %s", r.Code, r.Body)
			}
		})
	}
	t.Run("deactivated", func(t *testing.T) {
		ph := devPhone()
		id := te.seedUser(t, ph, "cashier")
		te.db.Exec(`UPDATE users SET is_active = false WHERE id = $1`, id) //nolint:errcheck
		if r := te.on("dev-W", http.MethodPost, "/api/v1/auth/login", LoginRequest{Phone: ph, Pin: "1234", App: weighApp}, nil); r.Code == http.StatusOK {
			t.Fatalf("a deactivated person signed in to Weigh & print")
		}
	})
}

func errMsg(rec *httptest.ResponseRecorder) string {
	var b struct{ Error struct{ Message string } }
	json.Unmarshal(rec.Body.Bytes(), &b) //nolint:errcheck
	return b.Error.Message
}

// LBL-5: a weigh session locked and unlocked stays a weigh session that is never the
// person's device — their PC till keeps working.
func TestLBL5_WeighUnlockKeepsTheTill(t *testing.T) {
	te := newTestEnv(t)
	oneDevice(t, holdTill)
	ph := devPhone()
	te.seedUser(t, ph, "cashier")
	pc := te.signIn(t, "dev-PC", "Counter PC", ph)
	w := sessionCookie(t, te.on("dev-W", http.MethodPost, "/api/v1/auth/login", LoginRequest{Phone: ph, Pin: "1234", App: weighApp}, nil))
	locked := sessionCookie(t, te.on("dev-W", http.MethodPost, "/api/v1/auth/lock", nil, w))
	r := te.on("dev-W", http.MethodPost, "/api/v1/auth/unlock", LoginRequest{Phone: ph, Pin: "1234"}, locked)
	if r.Code != http.StatusOK && r.Code != http.StatusNoContent {
		t.Fatalf("unlock: %d %s", r.Code, r.Body)
	}
	if r := te.on("dev-PC", http.MethodGet, "/api/v1/till/config", nil, pc); r.Code != http.StatusOK {
		t.Fatalf("unlocking the bench took the person off their PC till: %d %s", r.Code, r.Body)
	}
}
