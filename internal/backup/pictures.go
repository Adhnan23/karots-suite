package backup

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"karots-suite/internal/uploads"

	"github.com/jmoiron/sqlx"
)

// Product pictures beside local backups (BAK-13–15, CPY-7): one pictures/ folder per
// backups folder, each file named by its SHA-256 (plus its extension) so a picture is
// kept once however many products or backups name it; each backup lists address →
// file in Archive.Pictures.

const picturesDir = "pictures"

// savePictures copies every product picture the snapshot names into dir/pictures
// (each once) and returns address → file. A picture whose file is gone is left out.
func savePictures(ctx context.Context, db sqlx.QueryerContext, dir, uploadsRoot string) (map[string]string, error) {
	if uploadsRoot == "" {
		return nil, nil
	}
	// Setup's backup tool may be a newer build than the shop's schema: no pictures yet.
	var has bool
	if err := sqlx.GetContext(ctx, db, &has, `SELECT EXISTS (SELECT 1 FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'products' AND column_name = 'picture_url')`); err != nil || !has {
		return nil, err
	}
	var urls []string
	if err := sqlx.SelectContext(ctx, db, &urls, `SELECT DISTINCT picture_url FROM products WHERE picture_url <> ''`); err != nil {
		return nil, fmt.Errorf("product pictures: %w", err)
	}
	if len(urls) == 0 {
		return nil, nil
	}
	store := filepath.Join(dir, picturesDir)
	if err := os.MkdirAll(store, 0o755); err != nil {
		return nil, fmt.Errorf("pictures folder: %w", err)
	}
	up := uploads.Dir{Root: uploadsRoot}
	out := map[string]string{}
	for _, u := range urls {
		src, ok := up.Path(u)
		if !ok {
			continue
		}
		name, err := hashName(src)
		if errors.Is(err, os.ErrNotExist) {
			continue // already gone: the product says "picture missing" (PIC-5)
		}
		if err != nil {
			return nil, err
		}
		if err := copyOnce(src, filepath.Join(store, name)); err != nil {
			return nil, fmt.Errorf("keep picture: %w", err)
		}
		out[u] = name
	}
	return out, nil
}

// hashName is a file's SHA-256 with its extension.
func hashName(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)) + strings.ToLower(filepath.Ext(path)), nil
}

// copyOnce copies src to dst through a .tmp unless dst is there already.
func copyOnce(src, dst string) error {
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	return copyInto(src, dst, time.Now())
}

// RestorePictures puts back every picture arc lists that uploadsRoot lacks, from the
// first pictures folder (beside the backup, then the backups folder) that has it
// (BAK-14). It returns how many it put back and how many it found nowhere.
func RestorePictures(arc *Archive, uploadsRoot string, from ...string) (restored, missing int, err error) {
	up := uploads.Dir{Root: uploadsRoot}
	for u, name := range arc.Pictures {
		dst, ok := up.Path(u)
		if !ok || filepath.Base(name) != name {
			continue
		}
		if _, e := os.Stat(dst); e == nil {
			continue // names never change what's in them
		}
		found := false
		for _, dir := range from {
			src := filepath.Join(dir, picturesDir, name)
			if _, e := os.Stat(src); e != nil {
				continue
			}
			if e := os.MkdirAll(filepath.Dir(dst), 0o755); e != nil {
				return restored, missing, e
			}
			if e := copyInto(src, dst, time.Now()); e != nil {
				return restored, missing, e
			}
			found = true
			break
		}
		if found {
			restored++
		} else {
			missing++
		}
	}
	return restored, missing, nil
}

// archivePictures reads only the pictures list at the head of a backup file (it comes
// before the tables, so the rows are never decoded).
func archivePictures(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	dec := json.NewDecoder(gz)
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, fmt.Errorf("not a backup: %s", filepath.Base(path))
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, err
		}
		if key == "tables" {
			return nil, nil // written before pictures existed, or none
		}
		if key == "pictures" {
			var m map[string]string
			return m, dec.Decode(&m)
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

// prunePictures deletes from dir/pictures every file no backup in dir lists (BAK-15);
// a backup it can't read keeps every picture.
func prunePictures(dir string) error {
	store := filepath.Join(dir, picturesDir)
	have, err := os.ReadDir(store)
	if err != nil {
		return nil // no pictures folder: nothing to prune
	}
	found, err := filepath.Glob(filepath.Join(dir, "*"+fileSuffix))
	if err != nil {
		return err
	}
	needed := map[string]bool{}
	for _, b := range found {
		pics, err := archivePictures(b)
		if err != nil {
			return nil // never delete when unsure
		}
		for _, name := range pics {
			needed[name] = true
		}
	}
	for _, e := range have {
		// ponytail: a picture written in the last hour may belong to a backup still being
		// written beside this one (a safety copy while the scheduler rotates): it waits for
		// the next pass. A lock per folder would be exact if that ever isn't enough.
		if fi, err := e.Info(); err != nil || time.Since(fi.ModTime()) < time.Hour {
			continue
		}
		if !needed[e.Name()] {
			os.Remove(filepath.Join(store, e.Name())) //nolint:errcheck // tried again after the next backup
		}
	}
	return nil
}

// copyPictures copies the pictures a backup file lists from fromDir/pictures into
// toDir/pictures (each once); one fromDir lacks is skipped (CPY-7).
func copyPictures(backupFile, fromDir, toDir string) error {
	pics, err := archivePictures(backupFile)
	if err != nil || len(pics) == 0 {
		return nil // nothing it can name: the backup itself still goes (as before pictures)
	}
	if err := os.MkdirAll(filepath.Join(toDir, picturesDir), 0o755); err != nil {
		return err
	}
	for _, name := range pics {
		src := filepath.Join(fromDir, picturesDir, name)
		if _, err := os.Stat(src); err != nil || filepath.Base(name) != name {
			continue
		}
		if err := copyOnce(src, filepath.Join(toDir, picturesDir, name)); err != nil {
			return err
		}
	}
	return nil
}
