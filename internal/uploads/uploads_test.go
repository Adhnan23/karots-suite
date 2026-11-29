package uploads

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestSaveWritesUnderThePluginAndNamesAURL(t *testing.T) {
	d := Dir{Root: t.TempDir()}
	url, size, err := d.Save("demo", "png", strings.NewReader("hello"), 100)
	if err != nil || size != 5 || !strings.HasPrefix(url, "/uploads/demo/") || !strings.HasSuffix(url, ".png") {
		t.Fatalf("Save = %q %d %v", url, size, err)
	}
	if !d.Exists(url) {
		t.Fatalf("%s not there", url)
	}
}

func TestSavePastMaxLeavesNothing(t *testing.T) {
	d := Dir{Root: t.TempDir()}
	if _, _, err := d.Save("demo", "mp4", bytes.NewReader(make([]byte, 101)), 100); err != ErrTooBig {
		t.Fatalf("err = %v, want ErrTooBig", err)
	}
	left, _ := os.ReadDir(filepath.Join(d.Root, "demo"))
	if len(left) != 0 {
		t.Fatalf("left %d files (a .tmp?)", len(left))
	}
}

func TestSaveRefusesABadPluginOrExtension(t *testing.T) {
	d := Dir{Root: t.TempDir()}
	for _, c := range [][2]string{{"../x", "png"}, {"demo", "p/ng"}, {"", "png"}, {"demo", ""}} {
		if _, _, err := d.Save(c[0], c[1], strings.NewReader("x"), 10); err == nil {
			t.Fatalf("Save(%q, %q) accepted", c[0], c[1])
		}
	}
}

func TestRemoveStaysInsideTheFolder(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(filepath.Dir(root), "keep-me.txt")
	os.WriteFile(outside, []byte("x"), 0o644)
	t.Cleanup(func() { os.Remove(outside) })
	d := Dir{Root: root}
	if err := d.Remove("/uploads/../keep-me.txt"); err == nil {
		t.Fatal("Remove outside the folder accepted")
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatal("a file outside was removed")
	}
	if err := d.Remove("/uploads/demo/gone.png"); err != nil {
		t.Fatalf("a missing file must be fine: %v", err)
	}
	url, _, _ := d.Save("demo", "png", strings.NewReader("x"), 10)
	if err := d.Remove(url); err != nil || d.Exists(url) {
		t.Fatalf("Remove(%s) = %v, still there %v", url, err, d.Exists(url))
	}
}

func get(t *testing.T, d Dir, path, rng string) *httptest.ResponseRecorder {
	t.Helper()
	e := echo.New()
	e.GET("/uploads/*", d.Handler)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if rng != "" {
		req.Header.Set("Range", rng)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestHandlerServesRangesAndRefusesTheRest(t *testing.T) {
	d := Dir{Root: t.TempDir()}
	url, _, _ := d.Save("demo", "mp4", strings.NewReader(strings.Repeat("v", 1000)), 2000)
	if rec := get(t, d, url, "bytes=0-99"); rec.Code != http.StatusPartialContent || rec.Body.Len() != 100 {
		t.Fatalf("range: %d, %d bytes", rec.Code, rec.Body.Len())
	}
	if rec := get(t, d, url, ""); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") == "" {
		t.Fatalf("whole: %d, cache %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	if rec := get(t, d, "/uploads/demo/nope.mp4", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("missing: %d", rec.Code)
	}
	if rec := get(t, d, "/uploads/demo/", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("a folder listing: %d", rec.Code)
	}
	if rec := get(t, d, "/uploads/%2e%2e/%2e%2e/etc/passwd", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("../: %d", rec.Code)
	}
}
