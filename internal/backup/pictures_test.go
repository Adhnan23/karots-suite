package backup

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// picBackup writes a real backup in dir that lists one picture, with the picture in
// dir/pictures, at time mt.
func picBackup(t *testing.T, dir string, mt time.Time, pic, data string) string {
	t.Helper()
	os.MkdirAll(filepath.Join(dir, picturesDir), 0o755) //nolint:errcheck
	if err := os.WriteFile(filepath.Join(dir, picturesDir, pic), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	name := FileName("Sunil Super Mart", mt, false)
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	json.NewEncoder(gz).Encode(Archive{Version: FormatVersion, Pictures: map[string]string{"/uploads/products/a.jpg": pic}}) //nolint:errcheck
	gz.Close()
	f.Close()
	os.Chtimes(filepath.Join(dir, name), mt, mt) //nolint:errcheck
	return name
}

// CPY-7: the copy folder gets each backup's pictures (before the backup), and a fetch
// brings them back beside the local backups.
func TestCPY7_CopyFolderCarriesPictures(t *testing.T) {
	db, ctx := copiesDB(t), context.Background()
	local, place := t.TempDir(), t.TempDir()
	name := picBackup(t, local, copyBase, "abc.jpg", "the picture")
	SaveFolder(ctx, db, place, true)
	now := copyBase.Add(time.Hour)
	newTestCopier(db, local, &fakeCloud{}, &now).RunOnce(ctx)
	if got, err := os.ReadFile(filepath.Join(place, picturesDir, "abc.jpg")); err != nil || string(got) != "the picture" {
		t.Fatalf("CPY-7: the copy folder's picture: %q %v", got, err)
	}

	fresh := t.TempDir() // a new PC fetching from the USB
	c := newTestCopier(nil, fresh, &fakeCloud{}, &now)
	if _, err := c.Fetch(ctx, Copy{Kind: KindFolder, Path: place}, name); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(fresh, picturesDir, "abc.jpg")); err != nil || string(got) != "the picture" {
		t.Fatalf("CPY-7: fetched without its picture: %q %v", got, err)
	}
	f, _ := os.Open(filepath.Join(fresh, name))
	arc, err := ReadArchive(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	up := t.TempDir()
	if put, missing, err := RestorePictures(arc, up, fresh); put != 1 || missing != 0 || err != nil {
		t.Fatalf("BAK-14: put %d missing %d %v", put, missing, err)
	}
	if got, _ := os.ReadFile(filepath.Join(up, "products", "a.jpg")); string(got) != "the picture" {
		t.Fatalf("BAK-14: restored %q", got)
	}
}

// BAK-15's reader: the pictures list is read from the head of the file; an old
// backup (no list) names none, a broken one is an error (so nothing is pruned).
func TestArchivePictures(t *testing.T) {
	dir := t.TempDir()
	name := picBackup(t, dir, copyBase, "x.png", "x")
	if m, err := archivePictures(filepath.Join(dir, name)); err != nil || m["/uploads/products/a.jpg"] != "x.png" {
		t.Fatalf("got %v %v", m, err)
	}
	bad := filepath.Join(dir, "bad.json.gz")
	os.WriteFile(bad, []byte("not gzip"), 0o644) //nolint:errcheck
	if _, err := archivePictures(bad); err == nil {
		t.Fatal("a broken backup read as no pictures")
	}
}
