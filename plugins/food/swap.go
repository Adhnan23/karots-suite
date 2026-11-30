package food

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"karots-suite/internal/apperr"
	"karots-suite/internal/features/recipes"
	"karots-suite/internal/middleware"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

// SwapRequest: use To instead of From in these dishes (none = every dish using From),
// at From's amount × Factor (1 = the same). FOOD-13.
type SwapRequest struct {
	From    int64   `json:"from"`
	To      int64   `json:"to"`
	Factor  string  `json:"factor"`
	DishIDs []int64 `json:"dishIds"`
}

func (h handlers) swap(c echo.Context) error {
	var in SwapRequest
	if err := c.Bind(&in); err != nil {
		return apperr.BadRequest("invalid swap")
	}
	f, err := decimal.NewFromString(strings.TrimSpace(in.Factor))
	if err != nil || !f.IsPositive() {
		return apperr.Validation("the amount factor is above zero (1 = the same amount)")
	}
	n, err := Swap(c.Request().Context(), h.p.core.DB, in.From, in.To, f, in.DishIDs, middleware.CurrentUserID(c))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]int{"dishes": n})
}

// dishAmounts is one dish's amounts of the two ingredients, as recorded with a swap:
// From = A's, To = B's ("" = none), Yield = they are "one makes n" yields.
type dishAmounts struct {
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
	Yield bool   `json:"yield,omitempty"`
}

// Swap changes every chosen dish's recipe through core's recipe save in one
// transaction and records each dish's amounts before and after; answers how many
// dishes changed.
func Swap(ctx context.Context, db *sqlx.DB, from, to int64, factor decimal.Decimal, dishIDs []int64, by int64) (int, error) {
	if from <= 0 || to <= 0 || from == to {
		return 0, apperr.Validation("pick the ingredient to replace and a different one to use")
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, apperr.Internal("failed to swap", err)
	}
	defer tx.Rollback()
	var svc bool
	if err := tx.GetContext(ctx, &svc, `SELECT is_service FROM products WHERE id = $1 AND is_active`, to); err != nil || svc {
		return 0, apperr.Validation("the ingredient to use is a stocked product in the shop")
	}
	var dishes []int64
	if err := tx.SelectContext(ctx, &dishes, `SELECT product_id FROM product_recipes WHERE component_product_id = $1
		AND (COALESCE(cardinality($2::bigint[]), 0) = 0 OR product_id = ANY($2)) ORDER BY product_id`, from, pq.Array(dishIDs)); err != nil {
		return 0, apperr.Internal("failed to swap", err)
	}
	if len(dishes) == 0 {
		return 0, apperr.Validation("no chosen dish uses that ingredient")
	}
	repo := recipes.NewRepository(tx)
	before, after := map[int64]dishAmounts{}, map[int64]dishAmounts{}
	for _, dish := range dishes {
		cs, err := repo.For(ctx, dish)
		if err != nil {
			return 0, apperr.Internal("failed to swap", err)
		}
		a, b := -1, -1
		for i, c := range cs {
			switch c.ComponentProductID {
			case from:
				a = i
			case to:
				b = i
			}
		}
		old := cs[a]
		if old.YieldUnits.Valid && b >= 0 {
			return 0, apperr.Validation(`a dish with a "makes n" line already uses both: edit it in Services`)
		}
		switch {
		case old.YieldUnits.Valid: // "one makes n": more of it per plate means fewer plates from one
			before[dish] = dishAmounts{From: old.YieldUnits.Decimal.String(), Yield: true}
			cs[a].ComponentProductID, cs[a].YieldUnits.Decimal = to, old.YieldUnits.Decimal.DivRound(factor, 4)
			after[dish] = dishAmounts{To: cs[a].YieldUnits.Decimal.String(), Yield: true}
		case b >= 0 && cs[b].QtyPerUnit.Valid: // the dish already uses it: one line
			before[dish] = dishAmounts{From: old.QtyPerUnit.Decimal.String(), To: cs[b].QtyPerUnit.Decimal.String()}
			cs[b].QtyPerUnit.Decimal = cs[b].QtyPerUnit.Decimal.Add(old.QtyPerUnit.Decimal.Mul(factor)).Round(6)
			after[dish] = dishAmounts{To: cs[b].QtyPerUnit.Decimal.String()}
			cs = append(cs[:a], cs[a+1:]...)
		case b >= 0:
			return 0, apperr.Validation(`a dish with a "makes n" line already uses both: edit it in Services`)
		default:
			before[dish] = dishAmounts{From: old.QtyPerUnit.Decimal.String()}
			cs[a].ComponentProductID, cs[a].QtyPerUnit.Decimal = to, old.QtyPerUnit.Decimal.Mul(factor).Round(6)
			after[dish] = dishAmounts{To: cs[a].QtyPerUnit.Decimal.String()}
		}
		for _, c := range cs {
			if (c.QtyPerUnit.Valid && !c.QtyPerUnit.Decimal.IsPositive()) || (c.YieldUnits.Valid && !c.YieldUnits.Decimal.IsPositive()) {
				return 0, apperr.Validation("an amount would round to nothing")
			}
		}
		if err := repo.Replace(ctx, tx, dish, cs); err != nil {
			return 0, apperr.Internal("failed to swap", err)
		}
	}
	if err := rememberFirst(ctx, tx, to); err != nil {
		return 0, apperr.Internal("failed to swap", err)
	}
	if err := recordSwap(ctx, tx, from, to, factor.Round(4), by, before, after, 0); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, apperr.Internal("failed to swap", err)
	}
	return len(dishes), nil
}

func recordSwap(ctx context.Context, tx *sqlx.Tx, from, to int64, ratio decimal.Decimal, by int64, before, after map[int64]dishAmounts, backOf int64) error {
	bj, _ := json.Marshal(before)
	aj, _ := json.Marshal(after)
	if _, err := tx.ExecContext(ctx, `INSERT INTO food_recipe_changes (component_id, to_component_id, kind, ratio, by, before, after, back_of)
		VALUES ($1, $2, 'swap', $3, $4, $5, $6, NULLIF($7, 0))`, from, to, ratio, by, bj, aj, backOf); err != nil {
		return apperr.Internal("failed to swap", err)
	}
	return nil
}

// SwapBack undoes a swap in the dishes it changed: A back at its amount before, and
// B's line less what the swap added (gone when nothing of its own is left). A dish
// edited since keeps its own changes to B.
func SwapBack(ctx context.Context, db *sqlx.DB, id, by int64) (int, error) {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, apperr.Internal("failed to swap back", err)
	}
	defer tx.Rollback()
	var sw struct {
		From   int64           `db:"component_id"`
		To     int64           `db:"to_component_id"`
		Ratio  decimal.Decimal `db:"ratio"`
		Before []byte          `db:"before"`
		After  []byte          `db:"after"`
	}
	if err := tx.GetContext(ctx, &sw, `SELECT component_id, to_component_id, ratio, before, after FROM food_recipe_changes
		WHERE id = $1 AND kind = 'swap' AND back_of IS NULL AND NOT EXISTS (SELECT 1 FROM food_recipe_changes b WHERE b.back_of = $1)
		FOR UPDATE`, id); err != nil {
		return 0, apperr.NotFound("swap")
	}
	var before, after map[int64]dishAmounts
	if json.Unmarshal(sw.Before, &before) != nil || json.Unmarshal(sw.After, &after) != nil {
		return 0, apperr.Internal("failed to read the swap", nil)
	}
	repo := recipes.NewRepository(tx)
	back, now := map[int64]dishAmounts{}, map[int64]dishAmounts{}
	for dish, was := range before {
		cs, err := repo.For(ctx, dish)
		if err != nil {
			return 0, apperr.Internal("failed to swap back", err)
		}
		amt := func(v string) decimal.Decimal { d, _ := decimal.NewFromString(v); return d }
		added := amt(after[dish].To).Sub(amt(was.To)) // what the swap put on B's line
		keep := cs[:0]
		hasA := false
		for _, c := range cs {
			switch c.ComponentProductID {
			case sw.To:
				if was.Yield || !c.QtyPerUnit.Valid {
					back[dish] = dishAmounts{To: c.YieldUnits.Decimal.String(), Yield: true}
					continue // a yield line is the swapped line itself
				}
				back[dish] = dishAmounts{To: c.QtyPerUnit.Decimal.String()}
				c.QtyPerUnit.Decimal = c.QtyPerUnit.Decimal.Sub(added)
				if !c.QtyPerUnit.Decimal.IsPositive() {
					continue
				}
			case sw.From:
				hasA = true
				if !was.Yield && c.QtyPerUnit.Valid {
					c.QtyPerUnit.Decimal = c.QtyPerUnit.Decimal.Add(amt(was.From))
				}
			}
			keep = append(keep, c)
		}
		if !hasA {
			a := recipes.Component{ComponentProductID: sw.From}
			if was.Yield {
				a.YieldUnits = decimal.NewNullDecimal(amt(was.From))
			} else {
				a.QtyPerUnit = decimal.NewNullDecimal(amt(was.From))
			}
			keep = append(keep, a)
		}
		now[dish] = dishAmounts{From: was.From}
		if err := repo.Replace(ctx, tx, dish, keep); err != nil {
			return 0, apperr.Internal("failed to swap back", err)
		}
	}
	if err := recordSwap(ctx, tx, sw.To, sw.From, decimal.NewFromInt(1).DivRound(sw.Ratio, 4), by, back, now, id); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, apperr.Internal("failed to swap back", err)
	}
	return len(before), nil
}

// SwapDTO is a swap not yet swapped back: the Menu offers Swap back.
type SwapDTO struct {
	ID       int64  `json:"id" db:"id"`
	From     int64  `json:"from" db:"from_id"`
	To       int64  `json:"to" db:"to_id"`
	FromName string `json:"fromName" db:"from_name"`
	ToName   string `json:"toName" db:"to_name"`
	Factor   string `json:"factor" db:"factor"`
	Dishes   int    `json:"dishes" db:"dishes"`
}

func (h handlers) swaps(c echo.Context) error {
	out := []SwapDTO{}
	if err := h.p.core.DB.SelectContext(c.Request().Context(), &out, `
		SELECT c.id, c.component_id AS from_id, c.to_component_id AS to_id, f.name AS from_name, t.name AS to_name,
		       c.ratio::text AS factor, (SELECT count(*) FROM jsonb_object_keys(c.before)) AS dishes
		FROM food_recipe_changes c JOIN products f ON f.id = c.component_id JOIN products t ON t.id = c.to_component_id
		WHERE c.kind = 'swap' AND c.back_of IS NULL AND NOT EXISTS (SELECT 1 FROM food_recipe_changes b WHERE b.back_of = c.id)
		ORDER BY c.id DESC LIMIT 20`); err != nil {
		return apperr.Internal("failed to read the swaps", err)
	}
	return c.JSON(http.StatusOK, out)
}

// swapBack undoes a swap in the dishes it changed (FOOD-13).
func (h handlers) swapBack(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return apperr.BadRequest("invalid swap id")
	}
	n, err := SwapBack(c.Request().Context(), h.p.core.DB, id, middleware.CurrentUserID(c))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]int{"dishes": n})
}
