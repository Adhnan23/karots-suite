package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"karots-suite/internal/config"
	"karots-suite/internal/uploads"

	"github.com/labstack/echo/v4"
)

// The uploads folder is served from the configured folder, ahead of the SPA's catch-all.
func TestUploadsServedBeforeTheSPA(t *testing.T) {
	cfg := &config.Config{UploadsDir: t.TempDir()}
	url, _, err := uploads.Dir{Root: cfg.UploadsFolder()}.Save("demo", "png", strings.NewReader("png!"), 10)
	if err != nil {
		t.Fatal(err)
	}
	e := echo.New()
	mountUploads(e, cfg)
	e.GET("/*", func(c echo.Context) error { return c.String(http.StatusOK, "spa") })
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "png!" {
		t.Fatalf("%s: %d %q", url, rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/uploads/demo/missing.png", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing: %d (the SPA must not answer for a missing file)", rec.Code)
	}
}

func TestUploadsFolderDefaultsNextToTheProgram(t *testing.T) {
	if got := (&config.Config{}).UploadsFolder(); got != "uploads" {
		t.Fatalf("UploadsFolder() = %q, want uploads (the working folder is the install folder)", got)
	}
}
