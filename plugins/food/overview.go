package food

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"time"

	"karots-suite/internal/features/reports"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

// Week is the Food page for a period (FOOD-14, FOOD-15): what was spent on the
// kitchen, the dishes' sales, what was really used (counts), food cost %, and the
// usual food cost of the 28 days before it as a guide.
type Week struct {
	Figures
	FoodSales  decimal.Decimal
	NoRecipe   []Plates             // dishes sold with no recipe, most plates first
	LeftBefore *decimal.Decimal     // the latest count by the day before the period (nil = none)
	LeftAfter  *decimal.Decimal     // the latest count by its last day (nil = none)
	Used       decimal.Decimal      // put out + left before − left after (FOOD-15)
	Counted    bool                 // a count of its own moved it: Used isn't simply what was spent
	FoodCost   *decimal.NullDecimal // used ÷ food sales × 100, 1 place; invalid when nothing sold
	Usual      *decimal.NullDecimal // food cost % of the 28 days before it (a guide only)
}

type Plates struct {
	Name   string
	Plates decimal.Decimal
}

// Overview reads a period [from, to) of whole shop days.
func Overview(ctx context.Context, db *sqlx.DB, from, to time.Time) (Week, error) {
	f, err := Compute(ctx, db, from, to)
	if err != nil {
		return Week{}, err
	}
	w := Week{Figures: f, NoRecipe: []Plates{}}
	rows, err := reports.NewService(db).ServiceProfit(ctx, from, to)
	if err != nil {
		return w, err
	}
	var withRecipe []int64
	if err := db.SelectContext(ctx, &withRecipe, `SELECT DISTINCT product_id FROM product_recipes`); err != nil {
		return w, err
	}
	has := map[int64]bool{}
	for _, id := range withRecipe {
		has[id] = true
	}
	for _, r := range rows {
		w.FoodSales = w.FoodSales.Add(r.Revenue)
		if !has[r.ProductID] && r.Units.IsPositive() {
			w.NoRecipe = append(w.NoRecipe, Plates{Name: r.Name, Plates: r.Units})
		}
	}
	sort.Slice(w.NoRecipe, func(i, j int) bool { return w.NoRecipe[i].Plates.GreaterThan(w.NoRecipe[j].Plates) })
	a, err := adjust(ctx, db, from, to, f.PutOut)
	if err != nil {
		return w, err
	}
	w.LeftBefore, w.LeftAfter, w.Used, w.Counted = a.before, a.after, a.used, a.counted
	w.FoodCost = pct(w.Used, w.FoodSales)
	// The guide: the 28 days before, spent and counted the same way.
	pf, err := Compute(ctx, db, from.AddDate(0, 0, -28), from)
	if err != nil {
		return w, err
	}
	pa, err := adjust(ctx, db, from.AddDate(0, 0, -28), from, pf.PutOut)
	if err != nil {
		return w, err
	}
	prev, err := reports.NewService(db).ServiceProfit(ctx, from.AddDate(0, 0, -28), from)
	if err != nil {
		return w, err
	}
	sales := decimal.Zero
	for _, r := range prev {
		sales = sales.Add(r.Revenue)
	}
	w.Usual = pct(pa.used, sales)
	return w, nil
}

func pct(cost, sales decimal.Decimal) *decimal.NullDecimal {
	p := decimal.NullDecimal{}
	if sales.IsPositive() {
		p = decimal.NewNullDecimal(cost.Mul(decimal.NewFromInt(100)).DivRound(sales, 1))
	}
	return &p
}

type adjusted struct {
	before, after *decimal.Decimal
	used          decimal.Decimal
	counted       bool
}

// adjust turns a period's put out into what was used (FOOD-15): the latest count by
// the day before it starts, and the latest by its last day (none = nothing left).
func adjust(ctx context.Context, q sqlx.QueryerContext, from, to time.Time, putOut decimal.Decimal) (adjusted, error) {
	b, bID, err := latestCount(ctx, q, from.AddDate(0, 0, -1))
	if err != nil {
		return adjusted{}, err
	}
	a, aID, err := latestCount(ctx, q, to.AddDate(0, 0, -1))
	if err != nil {
		return adjusted{}, err
	}
	out := adjusted{before: b, after: a, used: putOut, counted: aID != bID}
	if b != nil {
		out.used = out.used.Add(*b)
	}
	if a != nil {
		out.used = out.used.Sub(*a)
	}
	return out, nil
}

// latestCount is what the latest count on or before day found left (nil = no count yet).
func latestCount(ctx context.Context, q sqlx.QueryerContext, day time.Time) (*decimal.Decimal, int64, error) {
	var c struct {
		ID    int64           `db:"id"`
		Worth decimal.Decimal `db:"worth"`
	}
	err := sqlx.GetContext(ctx, q, &c, `SELECT c.id, (SELECT COALESCE(SUM(l.worth), 0) FROM food_count_lines l WHERE l.count_id = c.id) AS worth
		FROM food_counts c WHERE c.day <= $1 ORDER BY c.day DESC LIMIT 1`, day.Format("2006-01-02"))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	return &c.Worth, c.ID, nil
}

// KitchenCost is Finance's "Kitchen costs" for [from, to): what was used beyond the
// recipes' booked cost (FOOD-4, FOOD-15).
func KitchenCost(ctx context.Context, q sqlx.QueryerContext, from, to time.Time) (decimal.Decimal, error) {
	f, err := Compute(ctx, q, from, to)
	if err != nil {
		return decimal.Zero, err
	}
	a, err := adjust(ctx, q, from, to, f.PutOut)
	if err != nil {
		return decimal.Zero, err
	}
	return a.used.Sub(f.Should), nil
}
