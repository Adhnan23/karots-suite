// Package battle is the customer screen's battle tests in a binary of their own: one shop per process (plugin
// hooks are process-wide). docs/rules/plugins/customerscreen.md.
package battle

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"karots-suite/internal/ledgercheck/ltest"
	_ "karots-suite/plugins/customerscreen"
)

func TestMain(m *testing.M) { os.Exit(ltest.Main(m)) }

const base = "/api/v1/x/customerscreen"

func pic() []byte {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 8))) //nolint:errcheck
	return b.Bytes()
}

// newScreen opens a screen and links it to c's till PC.
func newScreen(t *testing.T, s *ltest.Shop, c *ltest.Client) (key string) {
	t.Helper()
	var k struct{ Key, Code string }
	s.Must(t, s.Cashier.Do("POST", base+"/screens", nil, &k))
	s.Must(t, c.Do("POST", base+"/pair", map[string]string{"code": k.Code}, nil))
	return k.Key
}

// files lists what is in the shop's uploads folder for the plugin.
func files(s *ltest.Shop) []string {
	es, _ := os.ReadDir(filepath.Join(s.Uploads, "customerscreen"))
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

// PLG-1: nothing the customer screen does moves money or stock — and a real sale beside it is a sale as ever
// (CSC-4: the till's pushes and the sale are independent).
func TestPLG1_NothingMoves(t *testing.T) { // compares every table: runs alone
	s := ltest.Shared(t).Shop
	before := ltest.State(t, s.DB)
	newScreen(t, s, s.Cashier)
	var m struct{ ID int64 }
	s.Must(t, s.Admin.Upload(base+"/media", "a.png", pic(), &m))
	s.Must(t, s.Admin.Do("PUT", base+"/settings", map[string]any{"paidSeconds": 8, "idleBig": "Welcome", "colours": map[string]string{"bg": "#101820"}}, nil))
	s.Must(t, s.Cashier.Do("PUT", base+"/view", map[string]any{"lines": []any{}, "total": 120}, nil))
	s.Must(t, s.Cashier.Do("POST", base+"/paid", map[string]any{"total": 120, "change": 30}, nil))
	s.Must(t, s.Admin.Do("PUT", fmt.Sprintf("%s/media/%d", base, m.ID), map[string]int{"seconds": 9}, nil))
	s.Must(t, s.Admin.Do("DELETE", fmt.Sprintf("%s/media/%d", base, m.ID), nil, nil))
	ltest.Untouched(t, before, ltest.State(t, s.DB), ltest.MoneyAndStock)
	s.Audit(t)
}

// CSC-4 beside a real sale: a linked till sells and pushes; the sale is whole and the books balance.
func TestCSC4_ASaleWithAScreen(t *testing.T) {
	s := ltest.Shared(t).Shop
	p := s.Product(t, "Screen sale soap", "120", "10", nil)
	s.OpenTill(t, s.Cashier)
	newScreen(t, s, s.Cashier)
	s.Must(t, s.Cashier.Do("PUT", base+"/view", map[string]any{"lines": []map[string]any{{"key": 1, "name": "Screen sale soap", "qty": 2}}, "total": 240}, nil))
	var r struct{ ID int64 }
	s.Must(t, s.Cashier.Do("POST", "/api/v1/till/sales", map[string]any{"saleType": "retail", "discount": "0", "discountType": "fixed",
		"items": []map[string]any{{"productId": p, "quantity": "2"}}, "payments": []map[string]string{{"method": "cash", "amount": "300"}}}, &r))
	s.Must(t, s.Cashier.Do("POST", base+"/paid", map[string]any{"total": 240, "given": 300, "change": 60}, nil))
	if r.ID == 0 {
		t.Fatal("no sale")
	}
	s.Audit(t)
}

// PLG-5: bad requests are refused with a clear 4xx and change nothing.
func TestPLG5_Refusals(t *testing.T) { // compares every table: runs alone
	s := ltest.Shared(t).Shop
	before := ltest.State(t, s.DB)
	left := len(files(s))
	for _, c := range []struct {
		name string
		do   func() error
	}{
		{"wrong code", func() error { return s.Cashier.Do("POST", base+"/pair", map[string]string{"code": "000000"}, nil) }},
		{"no code", func() error { return s.Cashier.Do("POST", base+"/pair", map[string]string{}, nil) }},
		{"not a view", func() error { return s.Cashier.Do("PUT", base+"/view", "not json at all", nil) }},
		{"unknown key", func() error { return s.Cashier.Do("POST", base+"/ticket", map[string]string{"key": "nope"}, nil) }},
		{"cashier settings", func() error { return s.Cashier.Do("PUT", base+"/settings", map[string]any{"paidSeconds": 6}, nil) }},
		{"paid seconds 99", func() error { return s.Admin.Do("PUT", base+"/settings", map[string]any{"paidSeconds": 99}, nil) }},
		{"bad colour", func() error {
			return s.Admin.Do("PUT", base+"/settings", map[string]any{"paidSeconds": 6, "colours": map[string]string{"bg": "url(x)"}}, nil)
		}},
		{"admin design", func() error { return s.Admin.Do("PUT", base+"/design", map[string]string{"design": "tiles"}, nil) }},
		{"not a picture", func() error { return s.Admin.Upload(base+"/media", "a.jpg", []byte("%PDF-1.4"), nil) }},
		{"cashier upload", func() error { return s.Cashier.Upload(base+"/media", "a.png", pic(), nil) }},
		{"seconds on none", func() error { return s.Admin.Do("PUT", base+"/media/999999", map[string]int{"seconds": 8}, nil) }},
		{"seconds 1", func() error { return s.Admin.Do("PUT", base+"/media/999999", map[string]int{"seconds": 1}, nil) }},
		{"delete none", func() error { return s.Admin.Do("DELETE", base+"/media/999999", nil, nil) }},
		{"unlink none", func() error { return s.Admin.Do("DELETE", base+"/screens/999999", nil, nil) }},
		{"bad id", func() error { return s.Admin.Do("DELETE", base+"/screens/abc", nil, nil) }},
	} {
		if err := c.do(); err == nil {
			t.Errorf("PLG-5 %s: accepted", c.name)
		} else if se, ok := err.(*ltest.StatusError); !ok || se.Code >= 500 {
			t.Errorf("PLG-5 %s: %v, want a clear 4xx", c.name, err)
		}
	}
	if ch := ltest.Changed(before, ltest.State(t, s.DB)); len(ch) > 0 {
		t.Errorf("PLG-5: refused requests changed %v", ch)
	}
	if n := len(files(s)); n != left {
		t.Errorf("CSC-8: refused uploads left %d files", n-left)
	}
}

// PLG-4: a database failure at any statement leaves nothing behind — and a refused upload no file.
func TestPLG4_Sweep(t *testing.T) { // compares every table: runs alone
	s := ltest.Shared(t)
	s.Sweep(t, "settings", nil, func() error {
		return s.Shop.Admin.Do("PUT", base+"/settings", map[string]any{"paidSeconds": 7, "idleBig": "Sweep"}, nil)
	})
	s.Sweep(t, "upload", nil, func() error { return s.Shop.Admin.Upload(base+"/media", "s.png", pic(), nil) })
	var listed []string
	s.Must(t, s.Look.Select(&listed, `SELECT url FROM cs_media`))
	for _, f := range files(s.Shop) {
		found := false
		for _, u := range listed {
			found = found || strings.HasSuffix(u, "/"+f)
		}
		if !found {
			t.Errorf("PLG-4: a failed upload left the file %s behind", f)
		}
	}
	var k struct{ Key, Code string }
	s.Sweep(t, "pair", func() { s.Must(t, s.Shop.Cashier.Do("POST", base+"/screens", nil, &k)) }, func() error {
		return s.Shop.Cashier.Do("POST", base+"/pair", map[string]string{"code": k.Code}, nil)
	})
}

// PLG-7 / CSC-10: every table is in the data group; a backup carries the list and the screens.
func TestPLG7_DataGroup(t *testing.T) {
	s := ltest.Shared(t).Shop
	ltest.DataGroupHoldsTables(t, "customerscreen")
	newScreen(t, s, s.Cashier)
	s.Must(t, s.Admin.Upload(base+"/media", "kept.png", pic(), nil))
	restored := ltest.RoundTrip(t, s.DB)
	for _, tb := range []string{"cs_settings", "cs_media", "cs_screens"} {
		var a, b int
		s.Must(t, s.DB.Get(&a, `SELECT count(*) FROM `+tb))
		s.Must(t, restored.Get(&b, `SELECT count(*) FROM `+tb))
		if a != b {
			t.Errorf("CSC-10: %s has %d rows, %d after a backup and restore", tb, a, b)
		}
	}
}
