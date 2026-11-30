package food

import (
	"context"
	"encoding/json"

	"karots-suite/internal/apperr"
	"karots-suite/internal/features/recipes"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

// Suggestion is one ingredient whose last three reviews agree (FOOD-7), with what
// Apply would do to every recipe using it.
type Suggestion struct {
	ComponentID int64
	Name, Unit  string
	Ratio       decimal.Decimal
	Ratios      []decimal.Decimal // the three it came from, oldest first
	UptoReview  int64
	Recipes     []RecipeChange
}

// RecipeChange is one recipe's amount of the ingredient, before → after. Yield
// recipes ("makes n from one") divide by the ratio.
type RecipeChange struct {
	ProductID     int64  `db:"product_id"`
	Name          string `db:"name"`
	Yield         bool   `db:"yield"`
	Before, After decimal.Decimal
	Amount        decimal.Decimal `db:"amount"`
}

// CreepRow is a recipe amount (per dish) grown past 3 × the tolerance from its first.
type CreepRow struct {
	RecipeID, ComponentID int64
	Recipe, Component     string
	First, Now            decimal.Decimal
}

func tolerance(ctx context.Context, q sqlx.QueryerContext) (decimal.Decimal, error) {
	var tol decimal.Decimal
	err := sqlx.GetContext(ctx, q, &tol, `SELECT tolerance FROM food_settings WHERE id = 1`)
	return tol, err
}

// Suggestions are read from closed reviews not left out that came after the
// ingredient's last Apply or Dismiss (only = one ingredient, 0 = every one).
func Suggestions(ctx context.Context, q sqlx.QueryerContext, only int64) ([]Suggestion, error) {
	tol, err := tolerance(ctx, q)
	if err != nil {
		return nil, err
	}
	var ings []struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
		Unit string `db:"unit"`
	}
	if err := sqlx.SelectContext(ctx, q, &ings, `SELECT p.id, p.name, u.abbreviation AS unit FROM products p
		JOIN units u ON u.id = p.unit_id WHERE p.id IN (`+ingredientsSQL+`) AND ($1 = 0 OR p.id = $1) ORDER BY p.name`, only); err != nil {
		return nil, err
	}
	out := []Suggestion{}
	// ponytail: two queries per ingredient — a kitchen has tens; one grouped query if it slows.
	for _, ing := range ings {
		var rows []struct {
			Ratio decimal.Decimal `db:"ratio"`
			ID    int64           `db:"id"`
		}
		if err := sqlx.SelectContext(ctx, q, &rows, `SELECT l.ratio, r.id FROM food_review_lines l
			JOIN food_reviews r ON r.id = l.review_id
			WHERE l.product_id = $1 AND NOT r.left_out AND l.ratio IS NOT NULL
			  AND r.from_day > COALESCE((SELECT CASE WHEN c.kind = 'swap' THEN c.at::date ELSE fr.from_day END
			                              FROM food_recipe_changes c LEFT JOIN food_reviews fr ON fr.id = c.upto_review
			                              WHERE c.component_id = $1 OR c.to_component_id = $1 ORDER BY c.id DESC LIMIT 1), '-infinity'::date)
			ORDER BY r.from_day, r.id`, ing.ID); err != nil {
			return nil, err
		}
		ratios := make([]decimal.Decimal, len(rows))
		for i, r := range rows {
			ratios[i] = r.Ratio
		}
		avg, ok := Suggest(ratios, tol)
		if !ok {
			continue
		}
		s := Suggestion{ComponentID: ing.ID, Name: ing.Name, Unit: ing.Unit, Ratio: avg, Ratios: ratios[len(ratios)-3:], UptoReview: rows[len(rows)-1].ID}
		if err := sqlx.SelectContext(ctx, q, &s.Recipes, `SELECT r.product_id, p.name, r.yield_units IS NOT NULL AS yield,
			COALESCE(r.qty_per_unit, r.yield_units) AS amount FROM product_recipes r JOIN products p ON p.id = r.product_id
			WHERE r.component_product_id = $1 ORDER BY p.name`, ing.ID); err != nil {
			return nil, err
		}
		for i, rc := range s.Recipes {
			s.Recipes[i].Before = rc.Amount
			if rc.Yield {
				s.Recipes[i].After = rc.Amount.DivRound(avg, 4) // yield_units is numeric(14,4)
			} else {
				s.Recipes[i].After = rc.Amount.Mul(avg).Round(6) // qty_per_unit is numeric(14,6)
			}
		}
		out = append(out, s)
	}
	return out, nil
}

// Creeping lists recipe amounts grown past 3 × the tolerance from their first value (FOOD-6).
func Creeping(ctx context.Context, q sqlx.QueryerContext) ([]CreepRow, error) {
	tol, err := tolerance(ctx, q)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		RecipeID    int64           `db:"recipe_id"`
		ComponentID int64           `db:"component_id"`
		Recipe      string          `db:"recipe"`
		Component   string          `db:"component"`
		First       decimal.Decimal `db:"first"`
		Now         decimal.Decimal `db:"now"`
	}
	if err := sqlx.SelectContext(ctx, q, &rows, `SELECT f.recipe_id, f.component_id, rp.name AS recipe, cp.name AS component,
		f.amount AS first, COALESCE(r.qty_per_unit, ROUND(1 / r.yield_units, 6)) AS now
		FROM food_recipe_first f
		JOIN product_recipes r ON r.product_id = f.recipe_id AND r.component_product_id = f.component_id
		JOIN products rp ON rp.id = f.recipe_id JOIN products cp ON cp.id = f.component_id
		ORDER BY rp.name, cp.name`); err != nil {
		return nil, err
	}
	out := []CreepRow{}
	for _, r := range rows {
		if Creep(r.First, r.Now, tol) {
			out = append(out, CreepRow{r.RecipeID, r.ComponentID, r.Recipe, r.Component, r.First, r.Now})
		}
	}
	return out, nil
}

// rememberFirst keeps each recipe amount's first value, per dish (component 0 = all).
func rememberFirst(ctx context.Context, tx *sqlx.Tx, component int64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO food_recipe_first (recipe_id, component_id, amount)
		SELECT product_id, component_product_id, COALESCE(qty_per_unit, ROUND(1 / yield_units, 6)) FROM product_recipes
		WHERE $1 = 0 OR component_product_id = $1 ON CONFLICT DO NOTHING`, component)
	return err
}

// decide finds the ingredient's suggestion as it stands, under a lock so two
// owners can't both act on it, and checks it is the one the owner saw.
func decide(ctx context.Context, tx *sqlx.Tx, component int64, ratio decimal.Decimal) (Suggestion, error) {
	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM food_settings WHERE id = 1 FOR UPDATE`); err != nil {
		return Suggestion{}, apperr.Internal("failed to read the suggestion", err)
	}
	all, err := Suggestions(ctx, tx, component)
	if err != nil {
		return Suggestion{}, apperr.Internal("failed to read the suggestion", err)
	}
	for _, s := range all {
		if s.ComponentID == component {
			if !s.Ratio.Equal(ratio) {
				return s, apperr.Conflict("the suggestion changed — look again")
			}
			return s, nil
		}
	}
	return Suggestion{}, apperr.Conflict("there is no suggestion for this ingredient now")
}

func record(ctx context.Context, tx *sqlx.Tx, kind string, s Suggestion, by int64, before, after map[int64]string) error {
	b, _ := json.Marshal(before)
	a, _ := json.Marshal(after)
	_, err := tx.ExecContext(ctx, `INSERT INTO food_recipe_changes (component_id, kind, ratio, upto_review, by, before, after)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, s.ComponentID, kind, s.Ratio, s.UptoReview, by, b, a)
	return err
}

// Apply scales the ingredient in every recipe that uses it by the shown ratio,
// each recipe saved whole through core's recipe save, all in one transaction
// (FOOD-6). Only the owner's tap calls it.
func Apply(ctx context.Context, db *sqlx.DB, component int64, ratio decimal.Decimal, by int64) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return apperr.Internal("failed to apply", err)
	}
	defer tx.Rollback()
	s, err := decide(ctx, tx, component, ratio)
	if err != nil {
		return err
	}
	if err := rememberFirst(ctx, tx, component); err != nil {
		return apperr.Internal("failed to apply", err)
	}
	repo := recipes.NewRepository(tx)
	before, after := map[int64]string{}, map[int64]string{}
	for _, rc := range s.Recipes {
		if !rc.After.IsPositive() {
			return apperr.Validation(rc.Name + "'s amount would round to nothing")
		}
		cs, err := repo.For(ctx, rc.ProductID)
		if err != nil {
			return apperr.Internal("failed to apply", err)
		}
		for i, c := range cs {
			if c.ComponentProductID != component {
				continue
			}
			if rc.Yield {
				cs[i].YieldUnits = decimal.NewNullDecimal(rc.After)
			} else {
				cs[i].QtyPerUnit = decimal.NewNullDecimal(rc.After)
			}
		}
		if err := repo.Replace(ctx, tx, rc.ProductID, cs); err != nil {
			return apperr.Internal("failed to apply", err)
		}
		before[rc.ProductID], after[rc.ProductID] = rc.Before.String(), rc.After.String()
	}
	if err := record(ctx, tx, "apply", s, by, before, after); err != nil {
		return apperr.Internal("failed to apply", err)
	}
	return tx.Commit()
}

// Dismiss sets a suggestion aside; it comes back only from three newer qualifying reviews.
func Dismiss(ctx context.Context, db *sqlx.DB, component int64, ratio decimal.Decimal, by int64) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return apperr.Internal("failed to dismiss", err)
	}
	defer tx.Rollback()
	s, err := decide(ctx, tx, component, ratio)
	if err != nil {
		return err
	}
	if err := record(ctx, tx, "dismiss", s, by, map[int64]string{}, map[int64]string{}); err != nil {
		return apperr.Internal("failed to dismiss", err)
	}
	return tx.Commit()
}
