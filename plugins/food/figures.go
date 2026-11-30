package food

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

// Figures is a period's kitchen review (docs/rules/plugins/food.md FOOD-2–4).
// Trusted is false when a dish with no recipe sold: the recipe check can't
// tell its use from waste, so no line has a ratio (FOOD-16).
type Figures struct {
	PutOut, Should, Gap decimal.Decimal
	Trusted             bool
	Lines               []IngredientLine
}

// IngredientLine is one ingredient's quantities: put out (net) against what the
// sales say at today's recipes. Ratio is null unless both are above zero.
type IngredientLine struct {
	ProductID   int64               `db:"product_id"`
	Name        string              `db:"name"`
	Unit        string              `db:"unit"`
	PutOutQty   decimal.Decimal     `db:"put_out_qty"`
	PutOutWorth decimal.Decimal     `db:"put_out_worth"`
	ExpectedQty decimal.Decimal     `db:"expected_qty"`
	Ratio       decimal.NullDecimal `db:"-"`
}

// ingredientsSQL: the kitchen's items — counted by the store (frozen) and set up
// for the kitchen (not for sale) or used in a recipe (FOOD-14).
const ingredientsSQL = `SELECT p.id FROM products p WHERE p.stock_frozen
	AND (p.not_for_sale OR EXISTS (SELECT 1 FROM product_recipes r WHERE r.component_product_id = p.id))`

// noRecipeSoldSQL: a dish (a service, not a pass-through) with no recipe sold in [$1, $2).
const noRecipeSoldSQL = `SELECT EXISTS (SELECT 1 FROM sale_items si JOIN sales s ON s.id = si.sale_id JOIN products p ON p.id = si.product_id
	WHERE s.status <> 'void' AND s.created_at >= $1 AND s.created_at < $2 AND p.is_service AND NOT p.pass_through
	  AND NOT EXISTS (SELECT 1 FROM product_recipes r WHERE r.product_id = si.product_id))`

// Compute reads a period [from, to) from core's rows: to_shelf movements of
// ingredients (out minus back) and the booked cost of recipe sale lines. A
// returned dish stays in: it was cooked, and core books it as a loss (RET-11).
func Compute(ctx context.Context, q sqlx.QueryerContext, from, to time.Time) (Figures, error) {
	var f Figures
	if err := sqlx.GetContext(ctx, q, &f.Should, `SELECT COALESCE(SUM(si.cost_price * si.quantity), 0)::numeric(14,2)
		FROM sale_items si JOIN sales s ON s.id = si.sale_id JOIN products p ON p.id = si.product_id
		WHERE s.status <> 'void' AND s.created_at >= $1 AND s.created_at < $2 AND p.is_service
		  AND EXISTS (SELECT 1 FROM product_recipes r WHERE r.product_id = si.product_id)`, from, to); err != nil {
		return f, err
	}
	if err := sqlx.SelectContext(ctx, q, &f.Lines, `
		WITH ing AS (`+ingredientsSQL+`),
		out AS (
			SELECT m.product_id, -SUM(m.quantity) AS qty,
			       SUM(CASE WHEN m.quantity < 0 THEN m.cost ELSE -m.cost END) AS worth
			FROM stock_movements m JOIN ing ON ing.id = m.product_id
			WHERE m.type = 'to_shelf' AND m.created_at >= $1 AND m.created_at < $2
			GROUP BY m.product_id
		),
		expected AS (
			SELECT r.component_product_id AS product_id,
			       SUM(CASE WHEN r.yield_units IS NOT NULL THEN si.quantity / r.yield_units
			                ELSE si.quantity * r.qty_per_unit END) AS qty
			FROM sale_items si JOIN sales s ON s.id = si.sale_id
			JOIN product_recipes r ON r.product_id = si.product_id JOIN ing ON ing.id = r.component_product_id
			WHERE s.status <> 'void' AND s.created_at >= $1 AND s.created_at < $2
			GROUP BY r.component_product_id
		)
		SELECT p.id AS product_id, p.name, u.abbreviation AS unit,
		       COALESCE(o.qty, 0)::numeric(14,6) AS put_out_qty, COALESCE(o.worth, 0)::numeric(14,2) AS put_out_worth,
		       COALESCE(e.qty, 0)::numeric(14,6) AS expected_qty
		FROM ing JOIN products p ON p.id = ing.id JOIN units u ON u.id = p.unit_id
		LEFT JOIN out o ON o.product_id = p.id LEFT JOIN expected e ON e.product_id = p.id
		WHERE o.product_id IS NOT NULL OR e.product_id IS NOT NULL
		ORDER BY p.name`, from, to); err != nil {
		return f, err
	}
	var blind bool
	if err := sqlx.GetContext(ctx, q, &blind, noRecipeSoldSQL, from, to); err != nil {
		return f, err
	}
	f.Trusted = !blind
	for i, l := range f.Lines {
		f.PutOut = f.PutOut.Add(l.PutOutWorth)
		if f.Trusted && l.PutOutQty.IsPositive() && l.ExpectedQty.IsPositive() {
			f.Lines[i].Ratio = decimal.NewNullDecimal(l.PutOutQty.DivRound(l.ExpectedQty, 4))
		}
	}
	f.Gap = f.PutOut.Sub(f.Should)
	return f, nil
}
