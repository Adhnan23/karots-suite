package customerscreen

import (
	"slices"
	"testing"

	"karots-suite/internal/ledgercheck"
)

// Each of the plugin's checks fires on a row that breaks its rule, and the clean data passes.
func TestLedgerChecksFire(t *testing.T) {
	s, db := testStore(t)
	rules := func() []string {
		vs, err := ledgercheck.Run(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, v := range vs {
			out = append(out, v.Rule)
		}
		return out
	}
	_, _, code, _ := s.NewScreen(ctx)
	s.AddMedia(ctx, Media{Kind: "picture", URL: "/uploads/customerscreen/a.jpg", Size: 10, Seconds: 8}) //nolint:errcheck
	if got := rules(); slices.Contains(got, "CSC-1") || slices.Contains(got, "CSC-8") {
		t.Fatalf("clean data broke %v", got)
	}

	db.MustExec(`INSERT INTO cs_screens (key_hash, code, code_until) VALUES ('other', $1, now() + interval '5 minutes')`, code)
	if !slices.Contains(rules(), "CSC-1") {
		t.Fatal("two live screens with one code passed CSC-1")
	}
	db.MustExec(`DELETE FROM cs_screens WHERE key_hash = 'other'`)
	db.MustExec(`INSERT INTO cs_screens (key_hash, linked_at) VALUES ('linked', now())`)
	if !slices.Contains(rules(), "CSC-1") {
		t.Fatal("a linked screen with no device passed CSC-1")
	}
	db.MustExec(`DELETE FROM cs_screens WHERE key_hash = 'linked'`)

	db.MustExec(`UPDATE cs_media SET url = '/uploads/other/a.jpg'`)
	if !slices.Contains(rules(), "CSC-8") {
		t.Fatal("a file outside the plugin's folder passed CSC-8")
	}
	db.MustExec(`UPDATE cs_media SET url = '/uploads/customerscreen/a.mp4', kind = 'video', size = 51 * 1024 * 1024`)
	if !slices.Contains(rules(), "CSC-8") {
		t.Fatal("a 51 MB video passed CSC-8")
	}
	db.MustExec(`UPDATE cs_media SET kind = 'picture', size = 10`)
	for i := range 11 {
		db.MustExec(`INSERT INTO cs_media (kind, url, size) VALUES ('video', $1, 48 * 1024 * 1024)`, "/uploads/customerscreen/v"+string(rune('a'+i))+".mp4")
	}
	if !slices.Contains(rules(), "CSC-8") {
		t.Fatal("528 MB in all passed CSC-8")
	}
}
