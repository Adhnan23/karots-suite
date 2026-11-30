package customerscreen

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// Settings is the customer screen's look (cs_settings). Design is the system user's; the rest the admin's.
type Settings struct {
	Design          string            `json:"design"`
	Colours         map[string]string `json:"colours"`
	IdleBig         string            `json:"idleBig"`
	IdleSmall       string            `json:"idleSmall"`
	PaidBig         string            `json:"paidBig"`
	PaidSmall       string            `json:"paidSmall"`
	Ticker          []string          `json:"ticker"`
	AdsWhileSelling bool              `json:"adsWhileSelling"`
	PaidSeconds     int               `json:"paidSeconds"`
	OffersOff       []string          `json:"offersOff"` // offer sources switched off (CSC-15)
}

// Media is one slideshow file: the file lives at URL in the uploads folder.
type Media struct {
	ID       int64  `db:"id" json:"id"`
	Kind     string `db:"kind" json:"kind"` // picture | video
	URL      string `db:"url" json:"url"`
	Name     string `db:"name" json:"name"`
	Size     int64  `db:"size" json:"size"`
	Seconds  int    `db:"seconds" json:"seconds"` // a picture's time on screen; a video plays to its end
	Position int    `db:"position" json:"position"`
	Missing  bool   `db:"-" json:"missing,omitempty"` // its file isn't there (CSC-10)
}

// Screen is a page facing the customer and the till device it follows ("" = none yet).
type Screen struct {
	ID        int64      `db:"id" json:"id"`
	Name      string     `db:"name" json:"name"`
	Code      string     `db:"code" json:"-"`
	CodeUntil time.Time  `db:"code_until" json:"-"`
	Device    string     `db:"device" json:"device"`
	LinkedAt  *time.Time `db:"linked_at" json:"linkedAt"`
	LastSeen  *time.Time `db:"last_seen" json:"lastSeen"`
}

// ErrCode is a pairing code that is wrong, used or expired (CSC-1).
var ErrCode = errors.New("that code isn't right, or it has run out — read it off the screen again")

// ErrTooManyWaiting: too many screens wait to be paired (the new-screen route is public).
var ErrTooManyWaiting = errors.New("too many screens are waiting to be linked — link or close some first")

const codeLife = 10 * time.Minute

// maxWaiting bounds the screens waiting to be paired; TidyWaiting forgets ones idle a day.
const maxWaiting = 50

type Store struct{ db *sqlx.DB }

func NewStore(db *sqlx.DB) *Store { return &Store{db} }

func (s *Store) Settings(ctx context.Context) (Settings, error) {
	var r struct {
		Design, IdleBig, IdleSmall, PaidBig, PaidSmall string
		Colours                                        []byte
		Ticker                                         pq.StringArray
		AdsWhileSelling                                bool `db:"ads_while_selling"`
		PaidSeconds                                    int  `db:"paid_seconds"`
		OffersOff                                      pq.StringArray
	}
	err := s.db.QueryRowxContext(ctx, `SELECT design, colours, idle_big, idle_small, paid_big, paid_small, ticker,
		ads_while_selling, paid_seconds, offers_off FROM cs_settings WHERE id = 1`).
		Scan(&r.Design, &r.Colours, &r.IdleBig, &r.IdleSmall, &r.PaidBig, &r.PaidSmall, &r.Ticker, &r.AdsWhileSelling, &r.PaidSeconds, &r.OffersOff)
	if err != nil {
		return Settings{}, err
	}
	out := Settings{Design: r.Design, Colours: map[string]string{}, IdleBig: r.IdleBig, IdleSmall: r.IdleSmall,
		PaidBig: r.PaidBig, PaidSmall: r.PaidSmall, Ticker: []string(r.Ticker), AdsWhileSelling: r.AdsWhileSelling, PaidSeconds: r.PaidSeconds, OffersOff: []string(r.OffersOff)}
	if out.Ticker == nil {
		out.Ticker = []string{}
	}
	if out.OffersOff == nil {
		out.OffersOff = []string{}
	}
	return out, json.Unmarshal(r.Colours, &out.Colours)
}

// SaveSettings stores everything but the design (CSC-6).
func (s *Store) SaveSettings(ctx context.Context, in Settings) error {
	if in.OffersOff == nil {
		in.OffersOff = []string{}
	}
	c, err := json.Marshal(in.Colours)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE cs_settings SET colours = $1, idle_big = $2, idle_small = $3, paid_big = $4,
		paid_small = $5, ticker = $6, ads_while_selling = $7, paid_seconds = $8, offers_off = $9, updated_at = now() WHERE id = 1`,
		c, in.IdleBig, in.IdleSmall, in.PaidBig, in.PaidSmall, pq.Array(in.Ticker), in.AdsWhileSelling, in.PaidSeconds, pq.Array(in.OffersOff))
	return err
}

func (s *Store) SetDesign(ctx context.Context, design string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE cs_settings SET design = $1, updated_at = now() WHERE id = 1`, design)
	return err
}

func (s *Store) MediaList(ctx context.Context) ([]Media, error) {
	out := []Media{}
	return out, s.db.SelectContext(ctx, &out, `SELECT id, kind, url, name, size, seconds, position FROM cs_media ORDER BY position, id`)
}

// AddMedia lists a file already saved in the uploads folder, last in the slideshow.
func (s *Store) AddMedia(ctx context.Context, m Media) (Media, error) {
	err := s.db.GetContext(ctx, &m, `INSERT INTO cs_media (kind, url, name, size, seconds, position)
		VALUES ($1, $2, $3, $4, $5, COALESCE((SELECT max(position) + 1 FROM cs_media), 0))
		RETURNING id, kind, url, name, size, seconds, position`, m.Kind, m.URL, m.Name, m.Size, m.Seconds)
	return m, err
}

func (s *Store) MediaTotal(ctx context.Context) (int64, error) {
	var n int64
	return n, s.db.GetContext(ctx, &n, `SELECT COALESCE(sum(size), 0) FROM cs_media`)
}

// ReorderMedia puts the files in the order given (positions 0..n-1).
func (s *Store) ReorderMedia(ctx context.Context, ids []int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE cs_media m SET position = o.n - 1
		FROM unnest($1::bigint[]) WITH ORDINALITY AS o(id, n) WHERE m.id = o.id`, pq.Array(ids))
	return err
}

func (s *Store) UpdateMedia(ctx context.Context, id int64, seconds int) error {
	return one(s.db.ExecContext(ctx, `UPDATE cs_media SET seconds = $2 WHERE id = $1`, id, seconds))
}

// DeleteMedia removes the row and returns its file's URL (the caller removes the file after).
func (s *Store) DeleteMedia(ctx context.Context, id int64) (string, error) {
	var url string
	err := s.db.GetContext(ctx, &url, `DELETE FROM cs_media WHERE id = $1 RETURNING url`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", sql.ErrNoRows
	}
	return url, err
}

func hashKey(key string) string { h := sha256.Sum256([]byte(key)); return hex.EncodeToString(h[:]) }

func newCode() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000))
	return fmt.Sprintf("%06d", n.Int64())
}

// NewScreen makes a screen that follows no till yet: its key (shown once) and a pairing code.
func (s *Store) NewScreen(ctx context.Context) (id int64, key, code string, err error) {
	var waiting int
	if err := s.db.GetContext(ctx, &waiting, `SELECT count(*) FROM cs_screens WHERE device IS NULL`); err != nil {
		return 0, "", "", err
	}
	if waiting >= maxWaiting {
		return 0, "", "", ErrTooManyWaiting
	}
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	key = hex.EncodeToString(b)
	for range 5 { // a code clash among live codes: try another
		code = newCode()
		err = s.db.GetContext(ctx, &id, `INSERT INTO cs_screens (key_hash, code, code_until)
			SELECT $1, $2, now() + $3::interval
			WHERE NOT EXISTS (SELECT 1 FROM cs_screens WHERE code = $2 AND code_until > now()) RETURNING id`,
			hashKey(key), code, codeLife.String())
		if !errors.Is(err, sql.ErrNoRows) {
			return id, key, code, err
		}
	}
	return 0, "", "", err
}

const screenCols = `id, name, COALESCE(code, '') AS code, COALESCE(code_until, 'epoch') AS code_until,
	COALESCE(device, '') AS device, linked_at, last_seen`

func (s *Store) ScreenByKey(ctx context.Context, key string) (Screen, error) {
	var sc Screen
	return sc, s.db.GetContext(ctx, &sc, `SELECT `+screenCols+` FROM cs_screens WHERE key_hash = $1`, hashKey(key))
}

func (s *Store) ScreenByID(ctx context.Context, id int64) (Screen, error) {
	var sc Screen
	return sc, s.db.GetContext(ctx, &sc, `SELECT `+screenCols+` FROM cs_screens WHERE id = $1`, id)
}

// TidyWaiting forgets screens never linked and not seen for a day (a closed browser tab, a test).
func (s *Store) TidyWaiting(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM cs_screens WHERE device IS NULL AND linked_at IS NULL
		AND created_at < now() - interval '1 day' AND COALESCE(last_seen, created_at) < now() - interval '1 day'`)
	return err
}

// FreshCode gives a screen that follows no till a live pairing code (a new one when its last ran out).
func (s *Store) FreshCode(ctx context.Context, key string) (Screen, error) {
	sc, err := s.ScreenByKey(ctx, key)
	if err != nil || sc.Device != "" || sc.CodeUntil.After(time.Now()) {
		return sc, err
	}
	for range 5 {
		code := newCode()
		err = s.db.GetContext(ctx, &sc, `UPDATE cs_screens SET code = $2, code_until = now() + $3::interval
			WHERE id = $1 AND NOT EXISTS (SELECT 1 FROM cs_screens WHERE code = $2 AND code_until > now())
			RETURNING `+screenCols, sc.ID, code, codeLife.String())
		if !errors.Is(err, sql.ErrNoRows) {
			return sc, err
		}
	}
	return sc, err
}

// Pair links the screen showing a live code to the till device that typed it; the code is used up.
func (s *Store) Pair(ctx context.Context, code, device string) (int64, error) {
	var id int64
	err := s.db.GetContext(ctx, &id, `UPDATE cs_screens SET device = $2, linked_at = now(), code = NULL, code_until = NULL
		WHERE code = $1 AND code_until > now() RETURNING id`, code, device)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrCode
	}
	return id, err
}

func (s *Store) Screens(ctx context.Context) ([]Screen, error) {
	out := []Screen{}
	return out, s.db.SelectContext(ctx, &out, `SELECT `+screenCols+` FROM cs_screens WHERE device IS NOT NULL ORDER BY id`)
}

// LinkedTo counts the screens following a till device.
func (s *Store) LinkedTo(ctx context.Context, device string) (int, error) {
	var n int
	return n, s.db.GetContext(ctx, &n, `SELECT count(*) FROM cs_screens WHERE device = $1`, device)
}

// Unlink stops a screen following its till; it shows a new pairing code on its next ticket.
func (s *Store) Unlink(ctx context.Context, id int64) error {
	return one(s.db.ExecContext(ctx, `UPDATE cs_screens SET device = NULL, linked_at = NULL WHERE id = $1`, id))
}

// Seen notes when a screen last opened its stream (shown to the admin).
func (s *Store) Seen(ctx context.Context, id int64) {
	s.db.ExecContext(ctx, `UPDATE cs_screens SET last_seen = now() WHERE id = $1`, id) //nolint:errcheck // a note only
}

func one(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
