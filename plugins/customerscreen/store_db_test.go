package customerscreen

import (
	"context"
	"testing"
	"time"

	appdb "karots-suite/internal/db"
	"karots-suite/internal/ledgercheck/ltest"
	"karots-suite/plugins/customerscreen/migrations"

	"github.com/jmoiron/sqlx"
)

func testStore(t *testing.T) (*Store, *sqlx.DB) {
	t.Helper()
	db := ltest.NewDB(t)
	if err := appdb.RunMigrationsTable(db.DB, migrations.FS, "goose_db_version_customerscreen"); err != nil {
		t.Fatal(err)
	}
	return NewStore(db), db
}

var ctx = context.Background()

func TestSettingsStartWithTheirDefaults(t *testing.T) {
	s, _ := testStore(t)
	got, err := s.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Design != "split" || got.PaidBig != "Thank you!" || got.PaidSeconds != 6 || !got.AdsWhileSelling || len(got.Ticker) != 0 || got.Colours == nil {
		t.Fatalf("defaults: %+v", got)
	}
}

func TestSaveSettingsKeepsTheDesign(t *testing.T) {
	s, _ := testStore(t)
	if err := s.SetDesign(ctx, "tiles"); err != nil {
		t.Fatal(err)
	}
	want := Settings{Design: "poster", Colours: map[string]string{"bg": "#101010"}, IdleBig: "Welcome", IdleSmall: "Open 8–9",
		PaidBig: "Thank you!", PaidSmall: "Get well soon", Ticker: []string{"BP check Fridays"}, AdsWhileSelling: false, PaidSeconds: 8}
	if err := s.SaveSettings(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Settings(ctx)
	if got.Design != "tiles" {
		t.Fatalf("SaveSettings changed the design to %q (CSC-6: the system user's)", got.Design)
	}
	want.Design = "tiles"
	if got.IdleBig != want.IdleBig || got.PaidSmall != want.PaidSmall || got.Colours["bg"] != "#101010" || got.Ticker[0] != "BP check Fridays" || got.AdsWhileSelling || got.PaidSeconds != 8 {
		t.Fatalf("got %+v", got)
	}
}

func TestAPairingCodeLinksOnceAndOnlyWhileFresh(t *testing.T) {
	s, db := testStore(t)
	id, key, code, err := s.NewScreen(ctx)
	if err != nil || len(code) != 6 || len(key) != 64 {
		t.Fatalf("NewScreen = %d %q %q %v", id, key, code, err)
	}
	got, err := s.Pair(ctx, code, "till-a")
	if err != nil || got != id {
		t.Fatalf("Pair = %d %v", got, err)
	}
	sc, err := s.ScreenByKey(ctx, key)
	if err != nil || sc.Device != "till-a" || sc.Code != "" {
		t.Fatalf("after pairing: %+v %v", sc, err)
	}
	if _, err := s.Pair(ctx, code, "till-b"); err == nil {
		t.Fatal("a used code paired again (CSC-1)")
	}
	_, _, old, _ := s.NewScreen(ctx)
	db.MustExec(`UPDATE cs_screens SET code_until = now() - interval '1 second' WHERE code = $1`, old)
	if _, err := s.Pair(ctx, old, "till-a"); err == nil {
		t.Fatal("an expired code paired (CSC-1)")
	}
	if _, err := s.ScreenByKey(ctx, "nope"); err == nil {
		t.Fatal("an unknown key found a screen (CSC-9)")
	}
}

func TestAFreshCodeForAWaitingScreen(t *testing.T) {
	s, db := testStore(t)
	_, key, code, _ := s.NewScreen(ctx)
	db.MustExec(`UPDATE cs_screens SET code_until = now() - interval '1 second'`)
	sc, err := s.FreshCode(ctx, key)
	if err != nil || sc.Code == "" || sc.Code == code || !sc.CodeUntil.After(time.Now()) {
		t.Fatalf("FreshCode = %+v %v", sc, err)
	}
	if sc2, _ := s.FreshCode(ctx, key); sc2.Code != sc.Code {
		t.Fatal("a code still fresh was replaced")
	}
}

func TestUnlinkWaitsForAnotherPairing(t *testing.T) {
	s, _ := testStore(t)
	id, key, code, _ := s.NewScreen(ctx)
	s.Pair(ctx, code, "till-a") //nolint:errcheck
	if err := s.Unlink(ctx, id); err != nil {
		t.Fatal(err)
	}
	sc, _ := s.ScreenByKey(ctx, key)
	if sc.Device != "" {
		t.Fatalf("still follows %q", sc.Device)
	}
	if n, _ := s.LinkedTo(ctx, "till-a"); n != 0 {
		t.Fatalf("till-a still has %d screens", n)
	}
}

func TestMediaListOrderAndRemove(t *testing.T) {
	s, _ := testStore(t)
	a, err := s.AddMedia(ctx, Media{Kind: "picture", URL: "/uploads/customerscreen/a.jpg", Name: "a", Size: 10, Seconds: 8})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := s.AddMedia(ctx, Media{Kind: "video", URL: "/uploads/customerscreen/b.mp4", Name: "b", Size: 20, Seconds: 8})
	ls, _ := s.MediaList(ctx)
	if len(ls) != 2 || ls[0].ID != a.ID || ls[1].ID != b.ID {
		t.Fatalf("new files go last: %+v", ls)
	}
	if err := s.ReorderMedia(ctx, []int64{b.ID, a.ID}); err != nil {
		t.Fatal(err)
	}
	ls, _ = s.MediaList(ctx)
	if ls[0].ID != b.ID || ls[0].Position != 0 || ls[1].Position != 1 {
		t.Fatalf("reordered: %+v", ls)
	}
	if total, _ := s.MediaTotal(ctx); total != 30 {
		t.Fatalf("total = %d", total)
	}
	url, err := s.DeleteMedia(ctx, a.ID)
	if err != nil || url != a.URL {
		t.Fatalf("DeleteMedia = %q %v", url, err)
	}
	if err := s.UpdateMedia(ctx, b.ID, 15); err != nil {
		t.Fatal(err)
	}
	ls, _ = s.MediaList(ctx)
	if len(ls) != 1 || ls[0].Seconds != 15 {
		t.Fatalf("after delete + seconds: %+v", ls)
	}
}
