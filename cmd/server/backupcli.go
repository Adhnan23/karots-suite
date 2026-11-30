package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"karots-suite/internal/backup"
	"karots-suite/internal/config"
)

// Setup's two one-shot commands (uninstall, a move, a mode change): Setup never
// touches the shop's data itself — the installed program dumps it with -backup,
// the new one brings it back with -restore. Each prints one line Setup reads.

// backupTo writes one full snapshot into dir (tag "final", "before-move"…), with
// the product pictures from uploads beside it (BAK-13).
func backupTo(ctx context.Context, db *sqlx.DB, dir, uploads, tag string) (string, error) {
	return backup.WriteSnapshot(ctx, db, dir, uploads, time.Now(), tag)
}

// cliUploads is the uploads folder for Setup's -backup / -restore: UPLOADS_DIR, else
// uploads/ beside the program — Setup runs it from its own folder, not the install
// folder the till runs in (SET-13).
func cliUploads(cfg *config.Config) string {
	if cfg.UploadsDir != "" {
		return cfg.UploadsDir
	}
	exe, err := os.Executable()
	if err != nil {
		return cfg.UploadsFolder()
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return filepath.Join(filepath.Dir(exe), "uploads")
}

// restoreFrom replaces the shop's data with the backup file, then puts back the
// pictures from the pictures/ folder beside it (BAK-14). A bad file is refused
// before anything is touched.
func restoreFrom(ctx context.Context, db *sqlx.DB, file, uploads string) (backup.RestoreReport, error) {
	f, err := os.Open(file)
	if err != nil {
		return backup.RestoreReport{}, err
	}
	defer f.Close()
	arc, err := backup.ReadArchive(f)
	if err != nil {
		return backup.RestoreReport{}, err
	}
	rep, err := backup.RestoreArchive(ctx, db, arc)
	if err != nil {
		return rep, err
	}
	if put, missing, err := backup.RestorePictures(arc, uploads, filepath.Dir(file)); err != nil {
		fmt.Printf("pictures: %v\n", err) // the data is back; a picture left out only says "picture missing"
	} else if put+missing > 0 {
		fmt.Printf("pictures: %d put back, %d not found\n", put, missing)
	}
	return rep, nil
}

// tillStopped refuses a server-mode -backup / -restore while the till is
// serving (file mode already claims the port in startFileMode).
func tillStopped() error {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "3000"
	}
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("the till is running (port %s) — stop it first", port)
	}
	return ln.Close()
}

func printRestore(rep backup.RestoreReport) {
	fmt.Printf("restored: %d rows\n", rep.Rows)
	if len(rep.SkippedTables) > 0 {
		fmt.Printf("skipped tables: %s\n", strings.Join(rep.SkippedTables, ", "))
	}
	if len(rep.DroppedColumns) > 0 {
		fmt.Printf("dropped columns: %s\n", strings.Join(rep.DroppedColumns, ", "))
	}
}

// safetyCopy backs up a database that already holds a shop (products or sales)
// before a restore replaces it — a new PC whose server database isn't empty, a
// reinstall over a data folder. "" when there is nothing to keep.
func safetyCopy(ctx context.Context, db *sqlx.DB, dir, uploads string) (string, error) {
	for _, table := range []string{"products", "sales"} {
		var exists, rows bool
		if err := db.GetContext(ctx, &exists, `SELECT to_regclass($1) IS NOT NULL`, table); err != nil {
			return "", err
		}
		if !exists {
			continue
		}
		if err := db.GetContext(ctx, &rows, `SELECT EXISTS (SELECT 1 FROM `+table+`)`); err != nil {
			return "", err
		}
		if rows {
			return backupTo(ctx, db, dir, uploads, backup.BeforeRestoreTag)
		}
	}
	return "", nil
}
