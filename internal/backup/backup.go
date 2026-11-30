// Package backup implements a dependency-free logical backup/restore that runs
// entirely over the application's existing SQL connection — no pg_dump, no psql,
// no docker CLI. This matches the deployment model "ship a binary + a connection
// string": the Postgres it points at may live in a Docker container or on a
// remote VPS, and either way the binary can already talk to it.
//
// Only DATA is captured; the schema is owned by the embedded migrations (which
// run on startup), so a restore TRUNCATEs the existing tables and reloads rows.
// Every value is read and written as text (columns are cast with ::text on dump
// and bound as text parameters on restore), so Postgres' own input/output
// functions handle every type — numeric, timestamptz, jsonb, enums — exactly,
// driver-independently.
package backup

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"karots-suite/internal/plugin"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// FormatVersion is bumped if the on-disk shape ever changes incompatibly.
const FormatVersion = 1

// skipTable reports tables never dumped or touched on restore. All goose
// migration bookkeeping — core (goose_db_version) AND per-plugin
// (goose_db_version_<name>) — is owned by the embedded migrations that run at
// startup. Restoring an older snapshot must NOT rewind that record, or the next
// boot would try to re-run already-applied migrations. Matching the whole
// goose_db_version* family keeps plugin bookkeeping safe too. backup_copies
// describes this PC (its copy folder, its cloud switch), not the shop's data,
// and a backup must never carry where it is copied to.
func skipTable(name string) bool {
	return strings.HasPrefix(name, "goose_db_version") || name == "backup_copies"
}

// RestoreMode controls which tables a restore clears.
type RestoreMode int

const (
	// RestoreReplaceAll clears every current non-goose table so the DB ends up
	// exactly matching the backup. This is what a FULL backup restore uses — a
	// table present in the DB but absent from the archive (e.g. a plugin the
	// source binary didn't have) is emptied rather than left with stale rows.
	RestoreReplaceAll RestoreMode = iota
	// RestoreMerge clears only the tables the archive actually carries, for
	// selective/partial backups, so untouched plugins/tables are left alone.
	RestoreMerge
)

// tablesToClear decides which current tables a restore truncates. `existing` is
// the current DB's public tables, `archive` the table names the backup carries.
// goose bookkeeping is always preserved; order follows `existing`.
func tablesToClear(existing, archive []string, mode RestoreMode) []string {
	inArchive := make(map[string]bool, len(archive))
	for _, t := range archive {
		inArchive[t] = true
	}
	out := make([]string, 0, len(existing))
	for _, t := range existing {
		if skipTable(t) {
			continue
		}
		if mode == RestoreMerge && !inArchive[t] {
			continue
		}
		out = append(out, t)
	}
	return out
}

type Table struct {
	Name    string      `json:"name"`
	Columns []string    `json:"columns"`
	Rows    [][]*string `json:"rows"`
}

type Archive struct {
	Version     int      `json:"version"`
	GeneratedAt string   `json:"generated_at"`
	Partial     bool     `json:"partial,omitempty"` // true when some groups/tables were excluded
	Groups      []string `json:"groups,omitempty"`  // included plugin-group keys (partial dumps)
	// Pictures: product picture address → its file in the pictures/ folder beside the
	// backup (BAK-13). Before Tables, so pruning reads it without the rows.
	Pictures map[string]string `json:"pictures,omitempty"`
	Tables   []Table           `json:"tables"`
}

// DumpOpts selects what a dump includes. The zero value = a full backup.
type DumpOpts struct {
	Exclude []string            // table names to skip (from unticked plugin groups + setup-only deny-list)
	Partial bool                // record that this is a partial snapshot
	Groups  []string            // plugin-group keys included, recorded in the archive
	Zero    map[string][]string // table -> columns rewritten to "0" (e.g. balances in a setup-only export)
	// Pictures is recorded as the archive's pictures list (local backups only, BAK-13).
	Pictures map[string]string
}

// Dump writes a gzipped JSON snapshot of public table data to w. opts narrows
// which tables are included (zero value dumps everything).
func Dump(ctx context.Context, sdb *sqlx.DB, generatedAt string, w io.Writer, opts DumpOpts) error {
	// One snapshot for every table (BAK-1): read table by table, a sale landing
	// in between came back without its payments or its stock movement.
	tx, err := sdb.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // read-only
	return dumpFrom(ctx, tx, generatedAt, w, opts)
}

// dumpFrom is Dump through q, which must see one moment (a snapshot, or a
// transaction holding every table).
func dumpFrom(ctx context.Context, db sqlx.QueryerContext, generatedAt string, w io.Writer, opts DumpOpts) error {
	names, err := publicTables(ctx, db)
	if err != nil {
		return err
	}
	exclude := make(map[string]bool, len(opts.Exclude))
	for _, t := range opts.Exclude {
		exclude[t] = true
	}
	secret := secretColumns(plugin.CollectDataGroups())
	arc := Archive{Version: FormatVersion, GeneratedAt: generatedAt, Partial: opts.Partial, Groups: opts.Groups, Pictures: opts.Pictures}
	for _, t := range names {
		if exclude[t] {
			continue
		}
		cols, err := tableColumns(ctx, db, t)
		if err != nil {
			return err
		}
		rows, err := dumpRows(ctx, db, t, cols)
		if err != nil {
			return fmt.Errorf("dump %s: %w", t, err)
		}
		if zc := opts.Zero[t]; len(zc) > 0 {
			zeroColumns(cols, rows, zc)
		}
		setColumns(cols, rows, secret[t], "")
		arc.Tables = append(arc.Tables, Table{Name: t, Columns: cols, Rows: rows})
	}
	gz := gzip.NewWriter(w)
	defer gz.Close()
	enc := json.NewEncoder(gz)
	return enc.Encode(arc)
}

// RestoreReport says what a restore loaded and what it had to leave out
// because this build's schema differs from the one that wrote the backup.
type RestoreReport struct {
	Tables         int      `json:"tables"`
	Rows           int      `json:"rows"`
	SkippedTables  []string `json:"skippedTables"`  // in the backup, not in this schema (e.g. a plugin's)
	DroppedColumns []string `json:"droppedColumns"` // "table.column" in the backup, not in this schema
}

// Restore reads a gzipped JSON snapshot from r and replaces the current data
// with it, all in one transaction. Foreign keys are dropped for the load and
// re-added (validated) before commit, so insertion order never matters.
//
// Only the columns both the backup and this schema have are loaded, so a
// backup from an older or newer version still restores: a column this schema
// lacks is dropped (and reported), a column the backup lacks takes its default.
func Restore(ctx context.Context, db *sqlx.DB, r io.Reader) (RestoreReport, error) {
	arc, err := ReadArchive(r)
	if err != nil {
		return RestoreReport{}, err
	}
	return RestoreArchive(ctx, db, arc)
}

// ReadArchive decodes and checks a backup file without touching the database,
// so a bad file is refused before anything (even a safety copy) is written.
func ReadArchive(r io.Reader) (*Archive, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("not a valid backup file (gzip): %w", err)
	}
	defer gz.Close()
	var arc Archive
	if err := json.NewDecoder(gz).Decode(&arc); err != nil {
		return nil, fmt.Errorf("not a valid backup file (json): %w", err)
	}
	if arc.Version != FormatVersion {
		return nil, fmt.Errorf("unsupported backup version %d (expected %d)", arc.Version, FormatVersion)
	}
	return &arc, nil
}

// RestoreArchive loads a decoded archive (see Restore).
func RestoreArchive(ctx context.Context, db *sqlx.DB, arc *Archive) (RestoreReport, error) {
	rep, _, err := RestoreArchiveKeeping(ctx, db, arc, "", "")
	return rep, err
}

// lockRetry is how long a restore keeps trying to hold the whole shop still.
var lockRetry = time.Minute

// RestoreArchiveKeeping is RestoreArchive while tills may be working: it holds
// every table, writes a safety copy of the data as it is into safetyDir ("" =
// none) and replaces it in the same transaction, so nothing lands between the
// copy and the restore (BAK-6). It returns the safety copy's path.
// uploadsRoot gives the safety copy its pictures (BAK-13); the caller puts the
// restored backup's pictures back after (RestorePictures).
func RestoreArchiveKeeping(ctx context.Context, db *sqlx.DB, arc *Archive, safetyDir, uploadsRoot string) (RestoreReport, string, error) {
	deadline := time.Now().Add(lockRetry)
	for {
		rep, safety, err := restoreArchive(ctx, db, arc, safetyDir, uploadsRoot)
		var pe *pq.Error
		if errors.As(err, &pe) && pe.Code == "55P03" && time.Now().Before(deadline) { // lock_not_available
			time.Sleep(20 * time.Millisecond)
			continue
		}
		return rep, safety, err
	}
}

func restoreArchive(ctx context.Context, db *sqlx.DB, arc *Archive, safetyDir, uploadsRoot string) (RestoreReport, string, error) {
	var rep RestoreReport
	var safety string
	// A secret column comes in blank too — an older build's backup may carry it.
	secret := secretColumns(plugin.CollectDataGroups())
	for _, t := range arc.Tables {
		setColumns(t.Columns, t.Rows, secret[t.Name], "")
	}
	// Which dumped tables actually exist in the current schema.
	existing, err := publicTables(ctx, db)
	if err != nil {
		return rep, safety, err
	}
	exists := map[string]bool{}
	for _, t := range existing {
		exists[t] = true
	}

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return rep, safety, err
	}
	defer tx.Rollback()

	// Hold the whole shop still (NOWAIT: a restore waiting while holding some
	// tables could deadlock a sale; the caller tries again instead), then keep
	// a copy of it as it is.
	if len(existing) > 0 {
		quoted := make([]string, len(existing))
		for i, t := range existing {
			quoted[i] = quoteIdent(t)
		}
		if _, err := tx.ExecContext(ctx, `LOCK TABLE `+strings.Join(quoted, ", ")+` IN ACCESS EXCLUSIVE MODE NOWAIT`); err != nil {
			return rep, safety, err
		}
	}
	if safetyDir != "" {
		if safety, err = writeSnapshot(ctx, tx, safetyDir, uploadsRoot, time.Now(), BeforeRestoreTag); err != nil {
			return rep, safety, fmt.Errorf("could not save a copy of the current data first: %w", err)
		}
	}

	// Clear the tables we're about to reload. For a full restore (ReplaceAll)
	// this includes current tables absent from the archive — otherwise stale
	// rows (e.g. a plugin the source binary lacked) would survive the restore.
	archiveNames := make([]string, 0, len(arc.Tables))
	for _, t := range arc.Tables {
		archiveNames = append(archiveNames, t.Name)
	}
	// A full backup (Partial=false) replaces everything so stale tables absent
	// from the archive are cleared; a selective backup only touches its own.
	mode := RestoreReplaceAll
	if arc.Partial {
		mode = RestoreMerge
	}
	var toClear []string
	for _, name := range tablesToClear(existing, archiveNames, mode) {
		toClear = append(toClear, quoteIdent(name))
	}
	if len(toClear) > 0 {
		if _, err := tx.ExecContext(ctx, `TRUNCATE `+strings.Join(toClear, ", ")+` RESTART IDENTITY CASCADE`); err != nil {
			return rep, safety, fmt.Errorf("truncate failed: %w", err)
		}
	}

	// Drop the foreign keys and switch off user triggers (e.g. products →
	// auto-create stock row) for the load, restoring both before commit, so row
	// order never matters and triggers don't add rows the archive already has.
	// Done after TRUNCATE so CASCADE still clears referencing rows. This only
	// needs table ownership — installed shops run as the database owner, not a
	// superuser, so session_replication_role is not available to them.
	fks, err := dropForeignKeys(ctx, tx)
	if err != nil {
		return rep, safety, fmt.Errorf("drop foreign keys: %w", err)
	}
	var trigTables []string
	if err := tx.SelectContext(ctx, &trigTables, `
		SELECT DISTINCT tgrelid::regclass::text FROM pg_trigger t
		JOIN pg_class c ON c.oid = t.tgrelid
		WHERE NOT t.tgisinternal AND t.tgenabled <> 'D' AND c.relnamespace = 'public'::regnamespace`); err != nil {
		return rep, safety, err
	}
	for _, tbl := range trigTables {
		if _, err := tx.ExecContext(ctx, `ALTER TABLE `+tbl+` DISABLE TRIGGER USER`); err != nil {
			return rep, safety, fmt.Errorf("disable triggers on %s: %w", tbl, err)
		}
	}

	for _, t := range arc.Tables {
		if skipTable(t.Name) {
			continue
		}
		if !exists[t.Name] {
			rep.SkippedTables = append(rep.SkippedTables, t.Name)
			continue
		}
		cols, err := tableColumns(ctx, db, t.Name)
		if err != nil {
			return rep, safety, err
		}
		t, dropped := projectColumns(fillLegacyColumns(t, cols), cols)
		rep.DroppedColumns = append(rep.DroppedColumns, dropped...)
		rep.Tables++
		rep.Rows += len(t.Rows)
		if err := insertRows(ctx, tx, t); err != nil {
			return rep, safety, fmt.Errorf("restore %s: %w", t.Name, err)
		}
		if err := resetSequences(ctx, tx, t.Name, t.Columns); err != nil {
			return rep, safety, fmt.Errorf("reset sequences for %s: %w", t.Name, err)
		}
	}

	// Standalone receipt-number sequences (S-/CR-/DP-) are not owned by a column,
	// so resetSequences (which relies on pg_get_serial_sequence) cannot see them.
	// Advance them explicitly or the first post-restore receipt collides on the
	// unique receipt_no constraint.
	if err := resetReceiptSequences(ctx, tx, exists); err != nil {
		return rep, safety, fmt.Errorf("reset receipt sequences: %w", err)
	}

	for _, tbl := range trigTables {
		if _, err := tx.ExecContext(ctx, `ALTER TABLE `+tbl+` ENABLE TRIGGER USER`); err != nil {
			return rep, safety, fmt.Errorf("enable triggers on %s: %w", tbl, err)
		}
	}
	// Re-adding validates every key, so a backup with dangling references fails
	// here (and rolls back) instead of leaving broken data behind.
	for _, fk := range fks {
		if _, err := tx.ExecContext(ctx, `ALTER TABLE `+fk.Table+` ADD CONSTRAINT `+quoteIdent(fk.Name)+` `+fk.Def); err != nil {
			return rep, safety, fmt.Errorf("backup data breaks %s on %s: %w", fk.Name, fk.Table, err)
		}
	}

	return rep, safety, tx.Commit()
}

type foreignKey struct{ Table, Name, Def string }

// dropForeignKeys drops every FK in the public schema and returns their
// definitions so they can be re-added.
func dropForeignKeys(ctx context.Context, tx *sqlx.Tx) ([]foreignKey, error) {
	var fks []foreignKey
	err := tx.SelectContext(ctx, &fks, `
		SELECT conrelid::regclass::text AS table, conname AS name, pg_get_constraintdef(oid) AS def
		FROM pg_constraint
		WHERE contype = 'f' AND connamespace = 'public'::regnamespace
		ORDER BY conrelid::regclass::text, conname`)
	if err != nil {
		return nil, err
	}
	for _, fk := range fks {
		if _, err := tx.ExecContext(ctx, `ALTER TABLE `+fk.Table+` DROP CONSTRAINT `+quoteIdent(fk.Name)); err != nil {
			return nil, err
		}
	}
	return fks, nil
}

// --- helpers ---

func publicTables(ctx context.Context, db sqlx.QueryerContext) ([]string, error) {
	var all []string
	err := sqlx.SelectContext(ctx, db, &all,
		`SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename`)
	if err != nil {
		return nil, err
	}
	out := all[:0]
	for _, t := range all {
		if !skipTable(t) {
			out = append(out, t)
		}
	}
	return out, nil
}

func tableColumns(ctx context.Context, db sqlx.QueryerContext, table string) ([]string, error) {
	var cols []string
	err := sqlx.SelectContext(ctx, db, &cols, `
		SELECT column_name FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = $1
		ORDER BY ordinal_position`, table)
	return cols, err
}

func dumpRows(ctx context.Context, db sqlx.QueryerContext, table string, cols []string) ([][]*string, error) {
	sel := make([]string, len(cols))
	for i, c := range cols {
		sel[i] = quoteIdent(c) + "::text"
	}
	q := `SELECT ` + strings.Join(sel, ", ") + ` FROM ` + quoteIdent(table)
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out [][]*string
	for rows.Next() {
		raw := make([]sql.NullString, len(cols))
		ptrs := make([]any, len(cols))
		for i := range raw {
			ptrs[i] = &raw[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		rec := make([]*string, len(cols))
		for i := range raw {
			if raw[i].Valid {
				v := raw[i].String
				rec[i] = &v
			}
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// quoteIdent safely double-quotes a SQL identifier coming from the catalog.
func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
