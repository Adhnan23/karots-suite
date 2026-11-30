package food

import (
	"context"
	"net/http"
	"strings"
	"time"

	"karots-suite/internal/apperr"
	"karots-suite/internal/datetime"
	"karots-suite/internal/middleware"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

// Counting what's left (FOOD-15): Food's own record of the kitchen at the end of a
// day, at each item's cost then. Core's stock never changes for it.

type CountItemDTO struct {
	ID    int64  `json:"id" db:"id"`
	Name  string `json:"name" db:"name"`
	Unit  string `json:"unit" db:"unit"`
	Cost  string `json:"cost" db:"cost"`
	Spent string `json:"spent" db:"spent"` // put out in the last 28 days: the dearest are worth counting
	Qty   string `json:"qty" db:"qty"`     // this day's count so far, "" = not counted
}

// countSheet lists the kitchen's items, the most spent on first, with the day's count if any.
func (h handlers) countSheet(c echo.Context) error {
	day, err := countDay(c.QueryParam("day"))
	if err != nil {
		return err
	}
	out := []CountItemDTO{}
	if err := h.p.core.DB.SelectContext(c.Request().Context(), &out, `
		SELECT p.id, p.name, u.abbreviation AS unit, p.cost_price::text AS cost,
		       COALESCE((SELECT SUM(CASE WHEN m.quantity < 0 THEN m.cost ELSE -m.cost END) FROM stock_movements m
		                 WHERE m.product_id = p.id AND m.type = 'to_shelf' AND m.created_at >= $1::date - 28), 0)::numeric(14,2)::text AS spent,
		       COALESCE((SELECT l.qty::text FROM food_count_lines l JOIN food_counts fc ON fc.id = l.count_id
		                 WHERE fc.day = $1::date AND l.product_id = p.id), '') AS qty
		FROM products p JOIN units u ON u.id = p.unit_id
		WHERE p.is_active AND p.merged_into_id IS NULL AND p.id IN (`+ingredientsSQL+`)
		ORDER BY 5 DESC, p.name`, day); err != nil {
		return apperr.Internal("failed to read the kitchen items", err)
	}
	return c.JSON(http.StatusOK, out)
}

func countDay(raw string) (string, error) {
	if raw == "" {
		return time.Now().In(datetime.Location).Format("2006-01-02"), nil
	}
	d, err := time.ParseInLocation("2006-01-02", raw, datetime.Location)
	if err != nil {
		return "", apperr.Validation("the day is YYYY-MM-DD")
	}
	if d.After(time.Now().In(datetime.Location)) {
		return "", apperr.Validation("a count is for today or a day before")
	}
	return raw, nil
}

type CountRequest struct {
	Day   string `json:"day"`
	Lines []struct {
		ProductID int64  `json:"productId"`
		Qty       string `json:"qty"`
	} `json:"lines"`
}

func (h handlers) saveCount(c echo.Context) error {
	var in CountRequest
	if err := c.Bind(&in); err != nil {
		return apperr.BadRequest("invalid count")
	}
	day, err := countDay(strings.TrimSpace(in.Day))
	if err != nil {
		return err
	}
	ids, qtys := make([]int64, 0, len(in.Lines)), make([]decimal.Decimal, 0, len(in.Lines))
	for _, l := range in.Lines {
		q, err := decimal.NewFromString(strings.TrimSpace(l.Qty))
		if err != nil || q.IsNegative() {
			return apperr.Validation("each count is a quantity of zero or more")
		}
		ids, qtys = append(ids, l.ProductID), append(qtys, q.Round(6))
	}
	if err := SaveCount(c.Request().Context(), h.p.core.DB, day, ids, qtys, middleware.CurrentUserID(c)); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

// SaveCount keeps a day's count, replacing that day's earlier one, in one transaction.
func SaveCount(ctx context.Context, db *sqlx.DB, day string, ids []int64, qtys []decimal.Decimal, by int64) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return apperr.Internal("failed to save the count", err)
	}
	defer tx.Rollback()
	var n int
	if err := tx.GetContext(ctx, &n, `SELECT count(*) FROM products p WHERE p.id = ANY($1) AND p.id IN (`+ingredientsSQL+`)`, pq.Array(ids)); err != nil {
		return apperr.Internal("failed to save the count", err)
	}
	if n != len(ids) {
		return apperr.Validation("count only the kitchen's items, each once")
	}
	var id int64
	if err := tx.GetContext(ctx, &id, `INSERT INTO food_counts (day, by) VALUES ($1, $2)
		ON CONFLICT (day) DO UPDATE SET by = EXCLUDED.by, at = now() RETURNING id`, day, by); err != nil {
		return apperr.Internal("failed to save the count", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM food_count_lines WHERE count_id = $1`, id); err != nil {
		return apperr.Internal("failed to save the count", err)
	}
	for i, pid := range ids {
		if _, err := tx.ExecContext(ctx, `INSERT INTO food_count_lines (count_id, product_id, qty, worth)
			SELECT $1, p.id, $3, ROUND($3 * p.cost_price, 2) FROM products p WHERE p.id = $2`, id, pid, qtys[i]); err != nil {
			return apperr.Internal("failed to save the count", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return apperr.Internal("failed to save the count", err)
	}
	return nil
}

// setUp makes products kitchen items — counted by the store, never offered at the till —
// through core's freeze and not-for-sale (FOOD-14). Market buy calls it for what it buys.
func (h handlers) setUp(c echo.Context) error {
	if !middleware.MaySeeSuppliers(middleware.CurrentRole(c), middleware.CanHandleSuppliers(c)) {
		return apperr.Forbidden("only people who take in deliveries buy for the kitchen")
	}
	var in struct {
		ProductIDs []int64 `json:"productIds"`
	}
	if err := c.Bind(&in); err != nil || len(in.ProductIDs) == 0 {
		return apperr.BadRequest("pick the kitchen's items")
	}
	ctx := c.Request().Context()
	if _, err := h.p.core.Stock.Freeze(ctx, in.ProductIDs); err != nil {
		return err
	}
	if _, err := h.p.core.Products.SetNotForSale(ctx, in.ProductIDs, true); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
