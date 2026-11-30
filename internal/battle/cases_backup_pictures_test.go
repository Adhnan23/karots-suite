package battle

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"karots-suite/internal/backup"
	"karots-suite/internal/config"
	"karots-suite/internal/ledgercheck/ltest"
)

// picBackupShop is a battle shop with its own backups and uploads folders.
func picBackupShop(t *testing.T) (s *shop, backups, uploads string) {
	if testing.Short() {
		t.Skip("battle: skipped with -short")
	}
	backups, uploads = t.TempDir(), t.TempDir()
	db, dsn := ltest.NewDBWithDSN(t)
	s = newShopCfg(t, db, dsn, func(c *config.Config) { c.BackupDir, c.UploadsDir = backups, uploads })
	return s, backups, uploads
}

func (s *shop) picture(t *testing.T, data []byte) string {
	var up struct{ URL string }
	s.must(t, s.admin.upload("/api/v1/admin/products/picture", "p.png", data, &up))
	return up.URL
}

func (s *shop) setPicture(t *testing.T, id int64, url string) {
	s.must(t, s.db.Get(new(int), `UPDATE products SET picture_url = $2 WHERE id = $1 RETURNING 1`, id, url))
}

func (s *shop) signInAgain(t *testing.T) {
	var err error
	s.admin, err = newClient(s.h, "0770000001", "1234", fmt.Sprintf("battle-admin-%d", time.Now().UnixNano()))
	s.must(t, err)
}

func storeFiles(t *testing.T, dir string) []string {
	es, err := os.ReadDir(filepath.Join(dir, "pictures"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

func readArc(t *testing.T, path string) *backup.Archive {
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	arc, err := backup.ReadArchive(f)
	if err != nil {
		t.Fatal(err)
	}
	return arc
}

// BAK-13: a backup carries the pictures it names, each once by what's in it; a backup
// with nothing new adds no file; a picture already gone is left out, never a failure.
// BAK-14: a restore puts them back under their own addresses; one found nowhere leaves
// "picture missing", never a failed restore.
func TestBAK13_14_PicturesBesideBackups(t *testing.T) {
	t.Parallel()
	s, backups, uploads := picBackupShop(t)
	ctx := context.Background()
	a := s.picture(t, pngOf(40, 30))
	twin := s.picture(t, pngOf(40, 30)) // the same picture chosen again: another address, the same file
	c := s.picture(t, pngOf(50, 50))
	s.setPicture(t, s.prod["plain"], a)
	s.setPicture(t, s.prod["odd"], a)
	s.setPicture(t, s.prod["cheap"], twin)
	s.setPicture(t, s.prod["loose"], c)

	b1, err := backup.WriteSnapshot(ctx, s.db, backups, uploads, time.Now().Add(-2*time.Hour), "")
	s.must(t, err)
	if got := storeFiles(t, backups); len(got) != 2 {
		t.Fatalf("BAK-13: %d picture files kept, want 2 (a and its twin are one): %v", len(got), got)
	}
	arc := readArc(t, b1)
	if len(arc.Pictures) != 3 || arc.Pictures[a] == "" || arc.Pictures[a] != arc.Pictures[twin] || arc.Pictures[c] == "" {
		t.Fatalf("BAK-13: the backup lists %v", arc.Pictures)
	}
	st, _ := os.Stat(filepath.Join(backups, "pictures", arc.Pictures[a]))
	_, err = backup.WriteSnapshot(ctx, s.db, backups, uploads, time.Now().Add(-time.Hour), "")
	s.must(t, err)
	st2, _ := os.Stat(filepath.Join(backups, "pictures", arc.Pictures[a]))
	if len(storeFiles(t, backups)) != 2 || !st2.ModTime().Equal(st.ModTime()) {
		t.Error("BAK-13: a backup with nothing new wrote pictures again")
	}

	// A picture whose file is gone at backup time is left out; the backup still happens.
	s.must(t, os.Remove(filepath.Join(uploads, strings.TrimPrefix(c, "/uploads/"))))
	b3, err := backup.WriteSnapshot(ctx, s.db, backups, uploads, time.Now(), "")
	s.must(t, err)
	if _, ok := readArc(t, b3).Pictures[c]; ok {
		t.Error("BAK-13: a gone picture is listed")
	}

	// A new PC: no uploads at all. The first backup brings every picture back.
	s.must(t, os.RemoveAll(filepath.Join(uploads, "products")))
	s.must(t, s.admin.Do("POST", "/api/v1/admin/data/backups/"+filepath.Base(b1)+"/restore", nil, nil))
	s.signInAgain(t) // a restore signs the admin out (BAK-9)
	for _, u := range []string{a, twin, c} {
		got, err := os.ReadFile(filepath.Join(uploads, strings.TrimPrefix(u, "/uploads/")))
		if err != nil {
			t.Errorf("BAK-14: %s not put back: %v", u, err)
			continue
		}
		want, _ := os.ReadFile(filepath.Join(backups, "pictures", arc.Pictures[u]))
		if string(got) != string(want) {
			t.Errorf("BAK-14: %s put back with other bytes", u)
		}
	}
	var p picProduct
	s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/products/%d", s.prod["plain"]), nil, &p))
	if p.Picture != a || p.PictureMissing {
		t.Errorf("BAK-14: after the restore %+v", p)
	}

	// A picture found nowhere: the restore still goes through, the product says missing.
	s.must(t, os.RemoveAll(filepath.Join(uploads, "products")))
	s.must(t, os.Remove(filepath.Join(backups, "pictures", arc.Pictures[c])))
	s.must(t, s.admin.Do("POST", "/api/v1/admin/data/backups/"+filepath.Base(b1)+"/restore", nil, nil))
	s.signInAgain(t) // a restore signs the admin out (BAK-9)
	s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/products/%d", s.prod["loose"]), nil, &p))
	if p.Picture != c || !p.PictureMissing {
		t.Errorf("BAK-14: a picture found nowhere: %+v", p)
	}
	s.audit(t)
}

// BAK-13 (faults): pictures go in before the backup is named; a store that can't be
// written leaves no backup that names a picture which isn't there.
func TestBAK13_NoBackupWithoutItsPictures(t *testing.T) {
	t.Parallel()
	s, backups, uploads := picBackupShop(t)
	s.setPicture(t, s.prod["plain"], s.picture(t, pngOf(30, 30)))
	s.must(t, os.WriteFile(filepath.Join(backups, "pictures"), []byte("not a folder"), 0o644))
	if _, err := backup.WriteSnapshot(context.Background(), s.db, backups, uploads, time.Now(), ""); err == nil {
		t.Fatal("BAK-13: a backup went through without its pictures")
	}
	list, _ := backup.ListBackups(backups)
	if len(list) != 0 {
		t.Errorf("BAK-13: %d backups left behind", len(list))
	}
}

// BAK-15: rotation deletes a picture only when no kept backup lists it; an unreadable
// backup keeps every picture.
func TestBAK15_PicturesPrunedWithTheirBackups(t *testing.T) {
	t.Parallel()
	s, backups, uploads := picBackupShop(t)
	ctx := context.Background()
	old := s.picture(t, pngOf(30, 30))
	kept := s.picture(t, pngOf(60, 20))
	s.setPicture(t, s.prod["plain"], old)
	s.setPicture(t, s.prod["odd"], kept)
	b1, err := backup.WriteSnapshot(ctx, s.db, backups, uploads, time.Now().Add(-time.Hour), "")
	s.must(t, err)
	oldFile := readArc(t, b1).Pictures[old]
	s.setPicture(t, s.prod["plain"], "")
	_, err = backup.WriteSnapshot(ctx, s.db, backups, uploads, time.Now(), "")
	s.must(t, err)
	os.Chtimes(b1, time.Now().Add(-time.Hour), time.Now().Add(-time.Hour)) //nolint:errcheck
	for _, n := range storeFiles(t, backups) {                             // older than the hour a picture waits for its backup
		old := time.Now().Add(-2 * time.Hour)
		os.Chtimes(filepath.Join(backups, "pictures", n), old, old) //nolint:errcheck
	}

	junk := filepath.Join(backups, "shop-20200101-000000.json.gz")
	s.must(t, os.WriteFile(junk, []byte("not a backup"), 0o644))
	os.Chtimes(junk, time.Now().Add(-time.Minute), time.Now().Add(-time.Minute)) //nolint:errcheck
	_, err = backup.Rotate(backups, 2)                                           // b1 goes; the junk one stays and can't be read
	s.must(t, err)
	if _, err := os.Stat(filepath.Join(backups, "pictures", oldFile)); err != nil {
		t.Error("BAK-15: a picture went while a kept backup couldn't be read")
	}
	s.must(t, os.Remove(junk))
	_, err = backup.Rotate(backups, 2)
	s.must(t, err)
	if _, err := os.Stat(filepath.Join(backups, "pictures", oldFile)); err == nil {
		t.Error("BAK-15: a picture no kept backup lists is still there")
	}
	if len(storeFiles(t, backups)) != 1 {
		t.Errorf("BAK-15: pictures left %v, want only the kept one", storeFiles(t, backups))
	}
}
