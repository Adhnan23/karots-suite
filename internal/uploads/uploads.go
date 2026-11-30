// Package uploads is the files folder next to the program (uploads/<folder>/…): files kept outside the
// database, such as a customer screen's pictures and videos (a plugin's folder) and products' pictures
// (core's "products", PIC-1). The database keeps only the URL Save returns. The folder isn't backed up
// yet (CSC-10): a missing file is its owner's to report (PIC-5).
package uploads

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/labstack/echo/v4"
)

// ErrTooBig is returned by Save when the file is larger than its max; nothing is kept.
var ErrTooBig = errors.New("the file is too big")

var name = regexp.MustCompile(`^[a-z0-9]+$`)

// Dir is the uploads folder; Root is relative to the working folder (the install folder at a shop).
type Dir struct{ Root string }

// Save writes r as a new file of the plugin's, at most max bytes (.tmp, synced, renamed, so a cut leaves
// no half file under its name), and returns its URL: /uploads/<plugin>/<random>.<ext>.
func (d Dir) Save(plugin, ext string, r io.Reader, max int64) (url string, size int64, err error) {
	if !name.MatchString(plugin) || !name.MatchString(ext) {
		return "", 0, errors.New("uploads: bad plugin or extension")
	}
	dir := filepath.Join(d.Root, plugin)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", 0, err
	}
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	file := hex.EncodeToString(b) + "." + ext
	tmp, err := os.CreateTemp(dir, ".up-*.tmp")
	if err != nil {
		return "", 0, err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	size, err = io.Copy(tmp, io.LimitReader(r, max+1))
	if err == nil && size > max {
		err = ErrTooBig
	}
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(dir, file))
	}
	if err != nil {
		return "", 0, err
	}
	return "/uploads/" + plugin + "/" + file, size, nil
}

// Path maps a URL to its file, only inside Root and only /uploads/<folder>/<file>.
func (d Dir) Path(url string) (string, bool) { return d.file(url) }

// file maps a URL to its path, only inside Root and only /uploads/<plugin>/<file>.
func (d Dir) file(url string) (string, bool) {
	rest, ok := strings.CutPrefix(url, "/uploads/")
	if !ok || path.Clean("/"+rest) != "/"+rest {
		return "", false
	}
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || !name.MatchString(parts[0]) || parts[1] == "" || strings.HasPrefix(parts[1], ".") {
		return "", false
	}
	return filepath.Join(d.Root, parts[0], parts[1]), true
}

// Remove deletes the file a URL names; a missing file is fine, a URL outside the folder is refused.
func (d Dir) Remove(url string) error {
	p, ok := d.file(url)
	if !ok {
		return errors.New("uploads: not an uploads URL")
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Exists says whether the file a URL names is there.
func (d Dir) Exists(url string) bool {
	p, ok := d.file(url)
	if !ok {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}

// Handler serves GET /uploads/* (Range for video, cached a day: a file never changes under its name).
func (d Dir) Handler(c echo.Context) error {
	p, ok := d.file(c.Request().URL.Path)
	if !ok {
		return echo.ErrNotFound
	}
	f, err := os.Open(p)
	if err != nil {
		return echo.ErrNotFound
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return echo.ErrNotFound
	}
	c.Response().Header().Set("Cache-Control", "public, max-age=86400, immutable")
	http.ServeContent(c.Response(), c.Request(), st.Name(), st.ModTime(), f)
	return nil
}
