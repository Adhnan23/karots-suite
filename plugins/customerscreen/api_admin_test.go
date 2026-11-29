package customerscreen

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"karots-suite/internal/ledgercheck/ltest"
)

const base = "/api/v1/x/customerscreen"

func status(err error) int {
	var se *ltest.StatusError
	if errors.As(err, &se) {
		return se.Code
	}
	if err == nil {
		return 200
	}
	return -1
}

// systemClient signs in a person flagged as the system user (Appearance's owner).
func systemClient(t *testing.T, s *ltest.Shop) *ltest.Client {
	t.Helper()
	s.Must(t, s.Admin.Do("POST", "/api/v1/admin/users", map[string]any{"name": "Support", "phone": "0770000009", "role": "admin", "pin": "5678"}, nil))
	s.DB.MustExec(`UPDATE users SET is_system = true, must_change_pin = false WHERE phone = '0770000009'`)
	pin := os.Getenv("POS_SYSTEM_PIN") // a system user signs in with the system PIN (app.SystemPINValidator)
	if pin == "" {
		pin = "2273"
	}
	c, err := ltest.NewClient(s.H, "0770000009", pin, "sys-device")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func uploadFiles(t *testing.T, s *ltest.Shop) []string {
	t.Helper()
	var names []string
	filepath.WalkDir(filepath.Join(s.Uploads, "customerscreen"), func(p string, d os.DirEntry, err error) error { //nolint:errcheck
		if err == nil && !d.IsDir() {
			names = append(names, d.Name())
		}
		return nil
	})
	return names
}

func pngOf(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		img.Set(x, 0, color.RGBA{200, 80, 40, 255})
	}
	var b bytes.Buffer
	png.Encode(&b, img) //nolint:errcheck
	return b.Bytes()
}

// mp4 is the start of an MP4 file (an ftyp box) padded to n bytes.
func mp4(n int) []byte {
	b := make([]byte, n)
	copy(b, []byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'})
	return b
}

func TestSettingsAreTheAdminsAndTheDesignTheSystemUsers(t *testing.T) {
	s := ltest.NewShop(t)
	in := map[string]any{"colours": map[string]string{"bg": "#101820", "save": "oklch(70% 0.1 150)"}, "idleBig": "Welcome",
		"idleSmall": "", "paidBig": "Thank you!", "paidSmall": "Get well soon", "ticker": []string{"BP check Fridays", "  ", ""},
		"adsWhileSelling": false, "paidSeconds": 8, "design": "tiles"}
	if got := status(s.Cashier.Do("PUT", base+"/settings", in, nil)); got != 403 {
		t.Fatalf("cashier saved settings: %d (CSC-7)", got)
	}
	var out Settings
	s.Must(t, s.Admin.Do("PUT", base+"/settings", in, &out))
	if out.Design != "split" || out.PaidSmall != "Get well soon" || len(out.Ticker) != 1 || out.Colours["save"] == "" || out.AdsWhileSelling {
		t.Fatalf("saved: %+v (empty ticker lines dropped, the design not the admin's)", out)
	}
	for name, bad := range map[string]map[string]any{
		"paid seconds 1":  {"paidSeconds": 1},
		"paid seconds 31": {"paidSeconds": 31},
		"21 ticker lines": {"paidSeconds": 6, "ticker": strings.Split(strings.Repeat("x,", 21), ",")[:21]},
		"a 201-char line": {"paidSeconds": 6, "idleBig": strings.Repeat("x", 201)},
		"unknown colour":  {"paidSeconds": 6, "colours": map[string]string{"sky": "#fff"}},
		"not a colour":    {"paidSeconds": 6, "colours": map[string]string{"bg": "url(x)"}},
	} {
		if got := status(s.Admin.Do("PUT", base+"/settings", bad, nil)); got != 422 {
			t.Errorf("%s: %d, want 422", name, got)
		}
	}

	if got := status(s.Admin.Do("PUT", base+"/design", map[string]string{"design": "tiles"}, nil)); got != 404 {
		t.Fatalf("an admin set the design: %d (CSC-6)", got)
	}
	sys := systemClient(t, s)
	if got := status(sys.Do("PUT", base+"/design", map[string]string{"design": "neon"}, nil)); got != 422 {
		t.Fatalf("design neon: %d", got)
	}
	s.Must(t, sys.Do("PUT", base+"/design", map[string]string{"design": "tiles"}, nil))
	s.Must(t, s.Admin.Do("GET", base+"/settings", nil, &out))
	if out.Design != "tiles" {
		t.Fatalf("design = %q", out.Design)
	}
}

func TestPicturesAreScaledAndVideosKeptWithinLimits(t *testing.T) {
	s := ltest.NewShop(t)
	var m Media
	s.Must(t, s.Admin.Upload(base+"/media", "big.png", pngOf(3000, 1500), &m))
	if m.Kind != "picture" || !strings.HasPrefix(m.URL, "/uploads/customerscreen/") {
		t.Fatalf("picture: %+v", m)
	}
	rec := httptest.NewRecorder()
	s.H.ServeHTTP(rec, httptest.NewRequest("GET", m.URL, nil))
	img, _, err := image.Decode(rec.Body)
	if err != nil || img.Bounds().Dx() != 1920 || img.Bounds().Dy() != 960 {
		t.Fatalf("served picture: %v %v", err, img)
	}

	var v Media
	s.Must(t, s.Admin.Upload(base+"/media", "ad.mp4", mp4(4096), &v))
	if v.Kind != "video" || !strings.HasSuffix(v.URL, ".mp4") || v.Size != 4096 {
		t.Fatalf("video: %+v", v)
	}
	req := httptest.NewRequest("GET", v.URL, nil)
	req.Header.Set("Range", "bytes=0-99")
	rec = httptest.NewRecorder()
	s.H.ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent {
		t.Fatalf("a video's range: %d", rec.Code)
	}

	before := len(uploadFiles(t, s))
	for name, data := range map[string][]byte{
		"huge.mp4":  mp4(50<<20 + 1),
		"clip.mov":  mp4(100),
		"notes.jpg": []byte("%PDF-1.4 not a picture"),
		"ad.mp4":    []byte("not a video at all"),
	} {
		if got := status(s.Admin.Upload(base+"/media", name, data, nil)); got != 422 {
			t.Errorf("%s: %d, want 422 (CSC-8)", name, got)
		}
	}
	if got := status(s.Cashier.Upload(base+"/media", "ad.png", pngOf(10, 10), nil)); got != 403 {
		t.Errorf("a cashier uploaded: %d", got)
	}
	if after := len(uploadFiles(t, s)); after != before {
		t.Fatalf("refused files left %d files behind (CSC-8)", after-before)
	}
	s.Audit(t)
}

func TestTheWholeSlideshowStaysUnder500MB(t *testing.T) {
	s := ltest.NewShop(t)
	s.DB.MustExec(`INSERT INTO cs_media (kind, url, size) VALUES ('video', '/uploads/customerscreen/old.mp4', 499 * 1024 * 1024)`)
	before := len(uploadFiles(t, s))
	if got := status(s.Admin.Upload(base+"/media", "ad.mp4", mp4(2<<20), nil)); got != 422 {
		t.Fatalf("past 500 MB: %d", got)
	}
	if len(uploadFiles(t, s)) != before {
		t.Fatal("the refused file was left behind")
	}
}

func TestOrderSecondsDeleteAndAMissingFile(t *testing.T) {
	s := ltest.NewShop(t)
	var a, b Media
	s.Must(t, s.Admin.Upload(base+"/media", "a.png", pngOf(20, 20), &a))
	s.Must(t, s.Admin.Upload(base+"/media", "b.mp4", mp4(1000), &b))
	s.Must(t, s.Admin.Do("PUT", base+"/media/order", map[string]any{"ids": []int64{b.ID, a.ID}}, nil))
	s.Must(t, s.Admin.Do("PUT", fmt.Sprintf("%s/media/%d", base, a.ID), map[string]int{"seconds": 12}, nil))
	if got := status(s.Admin.Do("PUT", fmt.Sprintf("%s/media/%d", base, a.ID), map[string]int{"seconds": 1}, nil)); got != 422 {
		t.Fatalf("1 second: %d", got)
	}
	os.Remove(filepath.Join(s.Uploads, strings.TrimPrefix(b.URL, "/uploads/"))) // a new PC, a restore: the file is gone
	var ls []Media
	s.Must(t, s.Admin.Do("GET", base+"/media", nil, &ls))
	if len(ls) != 2 || ls[0].ID != b.ID || !ls[0].Missing || ls[1].Seconds != 12 || ls[1].Missing {
		t.Fatalf("list: %+v (CSC-10)", ls)
	}
	s.Must(t, s.Admin.Do("DELETE", fmt.Sprintf("%s/media/%d", base, a.ID), nil, nil))
	if strings.Contains(strings.Join(uploadFiles(t, s), ","), strings.TrimPrefix(a.URL, "/uploads/customerscreen/")) {
		t.Fatal("a deleted file was left on disk")
	}
	if got := status(s.Admin.Do("DELETE", fmt.Sprintf("%s/media/%d", base, a.ID), nil, nil)); got != 404 {
		t.Fatalf("deleting twice: %d", got)
	}
}

func TestAChangeReachesTheOpenScreens(t *testing.T) {
	s := ltest.NewShop(t)
	srv := httptest.NewServer(s.H)
	t.Cleanup(srv.Close)
	k := newScreen(t, s)
	ev, _ := stream(t, srv, getTicket(t, s, k.Key).Ticket)
	next(t, ev, "look")
	sys := systemClient(t, s)
	s.Must(t, sys.Do("PUT", base+"/design", map[string]string{"design": "clock"}, nil))
	if got := next(t, ev, "look"); !strings.Contains(got, `"design":"clock"`) {
		t.Fatalf("look = %s", got)
	}
	s.Must(t, s.Admin.Upload(base+"/media", "a.png", pngOf(20, 20), nil))
	if got := next(t, ev, "look"); !strings.Contains(got, `"kind":"picture"`) {
		t.Fatalf("look = %s", got)
	}
}

func TestTheLookCarriesTheShop(t *testing.T) {
	s := ltest.NewShop(t)
	s.DB.MustExec(`UPDATE settings SET shop_name = 'Iman Pharmacy', address = 'Main St, Kalpitiya', phone = '077 123 4567', logo_data = 'data:image/png;base64,AAAA'`)
	srv := httptest.NewServer(s.H)
	t.Cleanup(srv.Close)
	ev, _ := stream(t, srv, getTicket(t, s, newScreen(t, s).Key).Ticket)
	got := next(t, ev, "look")
	for _, want := range []string{`"name":"Iman Pharmacy"`, `"address":"Main St, Kalpitiya"`, `"phone":"077 123 4567"`, `"logo":"data:image/png;base64,AAAA"`, `"palette":"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("look lacks %s: %s", want, got)
		}
	}
}

func TestTheAdminReadsTheWholeLook(t *testing.T) {
	s := ltest.NewShop(t)
	var look struct {
		Settings Settings
		Media    []Media
		Shop     shopInfo
	}
	s.Must(t, s.Admin.Do("GET", base+"/look", nil, &look))
	if look.Settings.Design != "split" || look.Media == nil || look.Shop.Palette == "" {
		t.Fatalf("look: %+v", look)
	}
	if got := status(s.Cashier.Do("GET", base+"/look", nil, nil)); got != 403 {
		t.Fatalf("a cashier read the admin look: %d", got)
	}
}
