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
// kitchen, the dishes' sales, food cost %, and — with a count of what was left
// before and after — what was really used.
type Week struct {
	Figures
	FoodSales  decimal.Decimal
	NoRecipe   []Plates             // dishes sold with no recipe, most plates first
	LeftBefore *decimal.Decimal     // the count on the day before the period (nil = none)
	LeftAfter  *decimal.Decimal     // the count on its last day (nil = none)
	Used       *decimal.Decimal     // put out + left before − left after, when both counts exist
	FoodCost   *decimal.NullDecimal // used (or spent) ÷ food sales × 100, 1 place; invalid when nothing sold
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
	w.LeftBefore, err = countWorth(ctx, db, from.AddDate(0, 0, -1))
	if err != nil {
		return w, err
	}
	w.LeftAfter, err = countWorth(ctx, db, to.AddDate(0, 0, -1))
	if err != nil {
		return w, err
	}
	cost := f.PutOut
	if w.LeftBefore != nil && w.LeftAfter != nil {
		used := f.PutOut.Add(*w.LeftBefore).Sub(*w.LeftAfter)
		w.Used, cost = &used, used
	}
	pct := decimal.NullDecimal{}
	if w.FoodSales.IsPositive() {
		pct = decimal.NewNullDecimal(cost.Mul(decimal.NewFromInt(100)).DivRound(w.FoodSales, 1))
	}
	w.FoodCost = &pct
	return w, nil
}

// countWorth is what a day's count found left, nil when that day wasn't counted.
func countWorth(ctx context.Context, q sqlx.QueryerContext, day time.Time) (*decimal.Decimal, error) {
	var w decimal.NullDecimal
	err := sqlx.GetContext(ctx, q, &w, `SELECT (SELECT COALESCE(SUM(l.worth), 0) FROM food_count_lines l WHERE l.count_id = c.id)
		FROM food_counts c WHERE c.day = $1`, day.Format("2006-01-02"))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &w.Decimal, nil
}
