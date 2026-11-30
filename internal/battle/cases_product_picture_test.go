package battle

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"karots-suite/internal/config"
	"karots-suite/internal/ledgercheck/ltest"
)

func pictureShop(t *testing.T) (*shop, string) {
	if testing.Short() {
		t.Skip("battle: skipped with -short")
	}
	dir := t.TempDir()
	db, dsn := ltest.NewDBWithDSN(t)
	return newShopCfg(t, db, dsn, func(c *config.Config) { c.UploadsDir = dir }), dir
}

func pngOf(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, x%h, color.RGBA{200, 80, 20, 255})
	}
	var b bytes.Buffer
	png.Encode(&b, img) //nolint:errcheck
	return b.Bytes()
}

type picProduct struct {
	ID             int64
	Picture        string
	PictureMissing bool
	SellingPrice   string
	StockQty       string
}

// PIC-1: a picture is shrunk to fit 600 px and kept in uploads/products; a new product
// carries it from creation; anything that isn't one of upload's addresses is refused.
func TestPIC1_UploadShrinksAndKeeps(t *testing.T) {
	t.Parallel()
	s, dir := pictureShop(t)
	var up struct{ URL string }
	s.must(t, s.admin.upload("/api/v1/admin/products/picture", "photo.png", pngOf(1800, 1200), &up))
	if !strings.HasPrefix(up.URL, "/uploads/products/") {
		t.Fatalf("PIC-1: kept at %q", up.URL)
	}
	f, err := os.Open(filepath.Join(dir, strings.TrimPrefix(up.URL, "/uploads/")))
	if err != nil {
		t.Fatalf("PIC-1: the file isn't there: %v", err)
	}
	cfg, _, err := image.DecodeConfig(f)
	f.Close()
	if err != nil || cfg.Width != 600 || cfg.Height != 400 {
		t.Errorf("PIC-1: stored %dx%d (%v), want 600x400", cfg.Width, cfg.Height, err)
	}
	var p struct{ ID int64 }
	s.must(t, s.admin.Do("POST", "/api/v1/admin/products", map[string]any{"name": "Red shoe", "categoryId": s.cat,
		"unitId": s.unitPcs, "sellingPrice": "2500", "picture": up.URL}, &p))
	var got picProduct
	s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/products/%d", p.ID), nil, &got))
	if got.Picture != up.URL || got.PictureMissing {
		t.Errorf("PIC-1: product reads picture %q missing %v", got.Picture, got.PictureMissing)
	}
	var till picProduct
	s.must(t, s.till1.Do("GET", fmt.Sprintf("/api/v1/till/products/%d", p.ID), nil, &till))
	if till.Picture != up.URL {
		t.Errorf("PIC-3: the till reads picture %q", till.Picture)
	}

	for name, data := range map[string][]byte{"not a picture": []byte("hello, not a picture at all"), "too many pixels": pngOf(8001, 5000)} {
		if err := s.admin.upload("/api/v1/admin/products/picture", "x.png", data, nil); err == nil {
			t.Errorf("PIC-1: %s accepted", name)
		}
	}
	if n, _ := os.ReadDir(filepath.Join(dir, "products")); len(n) != 1 {
		t.Errorf("PIC-1: %d files kept, want only the good one", len(n))
	}
	for _, bad := range []string{"https://example.com/x.jpg", "/uploads/customerscreen/abc.jpg", "/uploads/products/../x.jpg", "/etc/passwd"} {
		if err := s.admin.Do("PUT", fmt.Sprintf("/api/v1/admin/products/%d", p.ID), map[string]any{"name": "Red shoe", "categoryId": s.cat,
			"unitId": s.unitPcs, "sellingPrice": "2500", "picture": bad}, nil); err == nil {
			t.Errorf("PIC-1: picture %q accepted", bad)
		}
	}
	s.audit(t)
}

// PIC-2: replace and remove change only the picture; a save that doesn't send one keeps
// it; the old file stays on disk. PIC-5: a missing file says so.
func TestPIC2_ReplaceRemoveMissing(t *testing.T) {
	t.Parallel()
	s, dir := pictureShop(t)
	id := s.prod["plain"]
	var a, b struct{ URL string }
	s.must(t, s.admin.upload("/api/v1/admin/products/picture", "a.png", pngOf(50, 50), &a))
	s.must(t, s.admin.upload("/api/v1/admin/products/picture", "b.png", pngOf(60, 60), &b))
	var before picProduct
	s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/products/%d", id), nil, &before))
	save := func(pic any) {
		body := map[string]any{"name": "Battle plain", "categoryId": s.cat, "unitId": s.unitPcs, "costPrice": "1", "sellingPrice": "100", "wholesalePrice": "100", "reorderAuto": false}
		if pic != nil {
			body["picture"] = pic
		}
		s.must(t, s.admin.Do("PUT", fmt.Sprintf("/api/v1/admin/products/%d", id), body, nil))
	}
	read := func() (p picProduct) {
		s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/products/%d", id), nil, &p))
		return p
	}
	save(a.URL)
	save(b.URL)
	if p := read(); p.Picture != b.URL || p.SellingPrice != before.SellingPrice || p.StockQty != before.StockQty {
		t.Errorf("PIC-2: after replace %+v (before %+v)", p, before)
	}
	if _, err := os.Stat(filepath.Join(dir, strings.TrimPrefix(a.URL, "/uploads/"))); err != nil {
		t.Errorf("PIC-2: the replaced file went: %v", err)
	}
	save(nil) // an app that doesn't know pictures
	if p := read(); p.Picture != b.URL {
		t.Errorf("PIC-2: a save without a picture changed it to %q", p.Picture)
	}
	os.Remove(filepath.Join(dir, strings.TrimPrefix(b.URL, "/uploads/"))) //nolint:errcheck
	if p := read(); !p.PictureMissing {
		t.Error("PIC-5: a gone file isn't reported missing")
	}
	var list struct{ Items []picProduct }
	s.must(t, s.admin.Do("GET", "/api/v1/admin/products?q=Battle+plain", nil, &list))
	found := false
	for _, r := range list.Items {
		if r.ID == id {
			found = r.PictureMissing
		}
	}
	if !found {
		t.Error("PIC-5: the Products list doesn't say picture missing")
	}
	save("")
	if p := read(); p.Picture != "" || p.PictureMissing {
		t.Errorf("PIC-2: after remove %+v", p)
	}
	s.audit(t)
}
