package main

import (
	"context"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"

	"karots-suite/internal/config"
	appdb "karots-suite/internal/db"
)

// scratchDB is an empty database of its own (DATABASE_URL's server), dropped after the test.
func scratchDB(t *testing.T) *sqlx.DB {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	admin, err := appdb.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	drop := func() { admin.Exec(`DROP DATABASE IF EXISTS backupcli_db WITH (FORCE)`) }
	drop()
	if _, err := admin.Exec(`CREATE DATABASE backupcli_db`); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(dsn)
	u.Path = "/backupcli_db"
	db, err := appdb.Connect(u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close(); drop(); admin.Close() })
	return db
}

func TestBackupRestoreRoundTrip(t *testing.T) {
	db := scratchDB(t)
	ctx := context.Background()
	db.MustExec(`CREATE TABLE things (id serial PRIMARY KEY, name text)`)
	db.MustExec(`INSERT INTO things (name) VALUES ('soap')`)

	path, err := backupTo(ctx, db, t.TempDir(), "", "final")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, "-final.json.gz") {
		t.Fatalf("path %q", path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	db.MustExec(`DELETE FROM things`)
	rep, err := restoreFrom(ctx, db, path, "")
	if err != nil {
		t.Fatal(err)
	}
	var n int
	db.Get(&n, `SELECT count(*) FROM things WHERE name = 'soap'`)
	if rep.Rows == 0 || n != 1 {
		t.Fatalf("rows %d, soap %d", rep.Rows, n)
	}
}

func TestRestoreRefusesBadFile(t *testing.T) {
	db := scratchDB(t)
	db.MustExec(`CREATE TABLE things (id serial PRIMARY KEY, name text)`)
	db.MustExec(`INSERT INTO things (name) VALUES ('soap')`)
	bad := filepath.Join(t.TempDir(), "x.json.gz")
	os.WriteFile(bad, []byte("hello"), 0o644)
	if _, err := restoreFrom(context.Background(), db, bad, ""); err == nil || !strings.Contains(err.Error(), "not a valid backup file") {
		t.Fatalf("err %v", err)
	}
	var n int
	db.Get(&n, `SELECT count(*) FROM things`)
	if n != 1 {
		t.Fatalf("data touched: %d rows", n)
	}
}

// I4: a restore over a database that already holds a shop keeps a safety copy
// first; an empty (new) one needs none.
func TestSafetyCopyBeforeRestore(t *testing.T) {
	db := scratchDB(t)
	ctx := context.Background()
	dir := t.TempDir()
	db.MustExec(`CREATE TABLE products (id serial PRIMARY KEY, name text)`)
	if p, err := safetyCopy(ctx, db, dir, ""); err != nil || p != "" {
		t.Fatalf("empty shop: %q %v", p, err)
	}
	db.MustExec(`INSERT INTO products (name) VALUES ('soap')`)
	p, err := safetyCopy(ctx, db, dir, "")
	if err != nil || !strings.HasSuffix(p, "-before-restore.json.gz") {
		t.Fatalf("%q %v", p, err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal(err)
	}
}

// SET-6: Setup's -backup / -restore refuse while the till is serving (server
// mode; file mode claims the port before its database starts).
func TestSET6_RefusedWhileTheTillRuns(t *testing.T) {
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	t.Setenv("SERVER_PORT", strconv.Itoa(ln.Addr().(*net.TCPAddr).Port))
	if err := tillStopped(); err == nil || !strings.Contains(err.Error(), "till is running") {
		t.Fatalf("SET-6: err %v", err)
	}
	ln.Close()
	if err := tillStopped(); err != nil {
		t.Fatalf("a stopped till refused: %v", err)
	}
}

// UPD-1: self-update is on only in a shop build (a channel and the bucket baked
// in) and SELF_UPDATE=off switches it off (a Docker / VPS image).
func TestSelfUpdateOnlyForShopBuilds(t *testing.T) {
	ch, base := updateChannel, updateBaseURL
	t.Cleanup(func() { updateChannel, updateBaseURL = ch, base })
	for _, c := range []struct {
		ch, base, env string
		want          bool
	}{{"c", "https://b", "", true}, {"", "https://b", "", false}, {"c", "", "", false}, {"c", "https://b", "off", false}} {
		updateChannel, updateBaseURL = c.ch, c.base
		t.Setenv("SELF_UPDATE", c.env)
		if got := selfUpdate(); got != c.want {
			t.Errorf("channel %q base %q SELF_UPDATE=%q: self-update %v, want %v", c.ch, c.base, c.env, got, c.want)
		}
	}
}

// SET-13: Setup runs -backup / -restore from its own folder; the program still finds
// the uploads beside itself (UPLOADS_DIR wins).
func TestCliUploadsBesideTheProgram(t *testing.T) {
	if got := cliUploads(&config.Config{UploadsDir: "/srv/up"}); got != "/srv/up" {
		t.Fatalf("UPLOADS_DIR: %q", got)
	}
	exe, _ := os.Executable()
	exe, _ = filepath.EvalSymlinks(exe)
	if got := cliUploads(&config.Config{}); got != filepath.Join(filepath.Dir(exe), "uploads") {
		t.Fatalf("beside the program: %q", got)
	}
}
