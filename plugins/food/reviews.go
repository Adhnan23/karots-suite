package food

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"karots-suite/internal/apperr"
	"karots-suite/internal/datetime"
	"karots-suite/internal/features/reports"
	"karots-suite/internal/plugin"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

// Review is a closed week or month: its figures as they were when it was
// closed, never recomputed (FOOD-5).
type Review struct {
	ID       int64            `db:"id"`
	Kind     string           `db:"kind"`
	FromDay  time.Time        `db:"from_day"`
	ToDay    time.Time        `db:"to_day"` // exclusive
	PutOut   decimal.Decimal  `db:"put_out"`
	Should   decimal.Decimal  `db:"should"`
	Gap      decimal.Decimal  `db:"gap"`
	Profit   decimal.Decimal  `db:"profit"`
	LeftOut  bool             `db:"left_out"`
	Note     string           `db:"note"`
	ClosedBy int64            `db:"closed_by"`
	ClosedAt time.Time        `db:"closed_at"`
	Lines    []IngredientLine `db:"-"`
}

// period is a review's [from, to) in the shop's days: a week starts on a
// Monday, a month on the 1st.
func period(kind string, fromDay time.Time) (time.Time, time.Time, error) {
	from := time.Date(fromDay.Year(), fromDay.Month(), fromDay.Day(), 0, 0, 0, 0, datetime.Location)
	switch kind {
	case "week":
		if from.Weekday() != time.Monday {
			return from, from, apperr.Validation("a week's review starts on a Monday")
		}
		return from, from.AddDate(0, 0, 7), nil
	case "month":
		if from.Day() != 1 {
			return from, from, apperr.Validation("a month's review starts on the 1st")
		}
		return from, from.AddDate(0, 1, 0), nil
	}
	return from, from, apperr.Validation("a review is a week or a month")
}

// profit is Finance's net profit for [from, to), plugin lines included — the
// food view's profit (FOOD-4).
func profit(ctx context.Context, db *sqlx.DB, from, to time.Time) (decimal.Decimal, error) {
	pl, err := reports.NewService(db).Compute(ctx, from, to)
	if err != nil {
		return decimal.Zero, err
	}
	net := pl.NetProfit
	for _, s := range plugin.PLIncomes() {
		amt, err := s.Amount(ctx, from, to)
		if err != nil {
			return decimal.Zero, err
		}
		net = net.Add(amt)
	}
	return net, nil
}

// Close stores a finished period's figures once (FOOD-5): sent twice, or two at
// once, it is one row and both get it back.
func Close(ctx context.Context, db *sqlx.DB, kind string, fromDay time.Time, by int64) (Review, error) {
	from, to, err := period(kind, fromDay)
	if err != nil {
		return Review{}, err
	}
	if time.Now().In(datetime.Location).Before(to) {
		if kind == "week" {
			return Review{}, apperr.Validation("this week isn't over yet")
		}
		return Review{}, apperr.Validation("this month isn't over yet")
	}
	if r, err := Get(ctx, db, kind, from); err == nil {
		return r, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return Review{}, apperr.Internal("failed to read the review", err)
	}
	f, err := Compute(ctx, db, from, to)
	if err != nil {
		return Review{}, apperr.Internal("failed to work out the review", err)
	}
	net, err := profit(ctx, db, from, to)
	if err != nil {
		return Review{}, apperr.Internal("failed to work out the profit", err)
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return Review{}, apperr.Internal("failed to close the review", err)
	}
	defer tx.Rollback()
	var id int64
	err = tx.GetContext(ctx, &id, `INSERT INTO food_reviews (kind, from_day, to_day, put_out, should, gap, profit, closed_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (kind, from_day) DO NOTHING RETURNING id`,
		kind, from.Format("2006-01-02"), to.Format("2006-01-02"), f.PutOut, f.Should, f.Gap, net, by)
	if errors.Is(err, sql.ErrNoRows) { // closed by someone else meanwhile
		return Get(ctx, db, kind, from)
	}
	if err != nil {
		return Review{}, apperr.Internal("failed to close the review", err)
	}
	for _, l := range f.Lines {
		if _, err := tx.ExecContext(ctx, `INSERT INTO food_review_lines (review_id, product_id, put_out_qty, put_out_worth,
			expected_qty, ratio) VALUES ($1, $2, $3, $4, $5, $6)`, id, l.ProductID, l.PutOutQty, l.PutOutWorth, l.ExpectedQty, l.Ratio); err != nil {
			return Review{}, apperr.Internal("failed to close the review", err)
		}
	}
	if err := rememberFirst(ctx, tx, 0); err != nil { // creep's starting points (FOOD-6)
		return Review{}, apperr.Internal("failed to close the review", err)
	}
	r, err := Get(ctx, tx, kind, from) // read inside: a close either answers or leaves nothing
	if err != nil {
		return Review{}, apperr.Internal("failed to read the review", err)
	}
	if err := tx.Commit(); err != nil {
		return Review{}, apperr.Internal("failed to close the review", err)
	}
	return r, nil
}

const reviewCols = `id, kind, from_day, to_day, put_out, should, gap, profit, left_out, note, closed_by, closed_at`

// Get reads one closed review with its lines (sql.ErrNoRows when not closed).
func Get(ctx context.Context, db sqlx.QueryerContext, kind string, from time.Time) (Review, error) {
	var r Review
	if err := sqlx.GetContext(ctx, db, &r, `SELECT `+reviewCols+` FROM food_reviews WHERE kind = $1 AND from_day = $2`,
		kind, from.Format("2006-01-02")); err != nil {
		return r, err
	}
	return r, lines(ctx, db, &r)
}

func lines(ctx context.Context, db sqlx.QueryerContext, r *Review) error {
	rows := []struct {
		IngredientLine
		Ratio decimal.NullDecimal `db:"ratio"`
	}{}
	if err := sqlx.SelectContext(ctx, db, &rows, `SELECT l.product_id, p.name, u.abbreviation AS unit, l.put_out_qty,
		l.put_out_worth, l.expected_qty, l.ratio FROM food_review_lines l JOIN products p ON p.id = l.product_id
		JOIN units u ON u.id = p.unit_id WHERE l.review_id = $1 ORDER BY p.name`, r.ID); err != nil {
		return err
	}
	r.Lines = make([]IngredientLine, len(rows))
	for i, x := range rows {
		r.Lines[i] = x.IngredientLine
		r.Lines[i].Ratio = x.Ratio
	}
	return nil
}

// List is every closed review with its lines, newest first.
// ponytail: one lines query per review — a shop closes ~52 a year; batch it if the page slows.
func List(ctx context.Context, db sqlx.QueryerContext) ([]Review, error) {
	out := []Review{}
	if err := sqlx.SelectContext(ctx, db, &out, `SELECT `+reviewCols+` FROM food_reviews ORDER BY from_day DESC, kind`); err != nil {
		return nil, err
	}
	for i := range out {
		if err := lines(ctx, db, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// SetLeftOut marks a closed review in or out of learning; only that changes (FOOD-5).
func SetLeftOut(ctx context.Context, db *sqlx.DB, id int64, leftOut bool, note string) error {
	if leftOut && note == "" {
		return apperr.Validation("say why this review is left out")
	}
	if !leftOut {
		note = ""
	}
	res, err := db.ExecContext(ctx, `UPDATE food_reviews SET left_out = $2, note = $3 WHERE id = $1`, id, leftOut, note)
	if err != nil {
		return apperr.Internal("failed to save the review", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperr.NotFound("review")
	}
	return nil
}
