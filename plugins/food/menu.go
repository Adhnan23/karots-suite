package food

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"karots-suite/internal/apperr"
	"karots-suite/internal/features/products"
	"karots-suite/internal/features/recipes"
	"karots-suite/internal/middleware"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
)

// The Menu (FOOD-12): dishes are core services, their recipes core's. Food reads
// them and saves a dish with its recipe (and any new ingredient) in one transaction.

type MenuDTO struct {
	Dishes      []DishDTO       `json:"dishes"`
	Ingredients []IngredientDTO `json:"ingredients"` // every stocked product a dish may use, ingredients first
}

type DishDTO struct {
	ID         int64         `json:"id" db:"id"`
	Name       string        `json:"name" db:"name"`
	Price      string        `json:"price" db:"price"`
	CategoryID int64         `json:"categoryId" db:"category_id"`
	Category   string        `json:"category" db:"category"`
	Cost       string        `json:"cost" db:"-"`     // per plate, from today's ingredient costs
	Editable   bool          `json:"editable" db:"-"` // false: a "makes n" line — edit it in Services
	Lines      []DishLineDTO `json:"lines" db:"-"`
}

type DishLineDTO struct {
	ProductID int64  `json:"productId" db:"product_id"`
	Name      string `json:"name" db:"name"`
	Unit      string `json:"unit" db:"unit"`
	Amount    string `json:"amount" db:"amount"` // in the ingredient's unit
	Yield     bool   `json:"yield" db:"yield"`
	Cost      string `json:"cost" db:"cost"` // the ingredient's cost price per unit
}

type IngredientDTO struct {
	ID         int64  `json:"id" db:"id"`
	Name       string `json:"name" db:"name"`
	Unit       string `json:"unit" db:"unit"`
	Cost       string `json:"cost" db:"cost"`
	Ingredient bool   `json:"ingredient" db:"ingredient"` // frozen and used in a recipe or not for sale
}

func (h handlers) menu(c echo.Context) error {
	ctx := c.Request().Context()
	db := h.p.core.DB
	out := MenuDTO{Dishes: []DishDTO{}, Ingredients: []IngredientDTO{}}
	if err := db.SelectContext(ctx, &out.Dishes, `SELECT p.id, p.name, p.selling_price::numeric(14,2)::text AS price,
		p.category_id, c.name AS category FROM products p JOIN categories c ON c.id = p.category_id
		WHERE p.is_service AND NOT p.pass_through AND p.is_active AND p.merged_into_id IS NULL ORDER BY c.name, p.name`); err != nil {
		return apperr.Internal("failed to read the menu", err)
	}
	var lines []struct {
		DishID int64 `db:"dish_id"`
		DishLineDTO
	}
	if err := db.SelectContext(ctx, &lines, `SELECT r.product_id AS dish_id, r.component_product_id AS product_id, p.name,
		u.abbreviation AS unit, COALESCE(r.qty_per_unit, r.yield_units)::text AS amount, r.yield_units IS NOT NULL AS yield,
		p.cost_price::text AS cost
		FROM product_recipes r JOIN products p ON p.id = r.component_product_id JOIN units u ON u.id = p.unit_id
		ORDER BY p.name`); err != nil {
		return apperr.Internal("failed to read the menu", err)
	}
	for i := range out.Dishes {
		d := &out.Dishes[i]
		d.Lines, d.Editable = []DishLineDTO{}, true
		cost := decimal.Zero
		for _, l := range lines {
			if l.DishID != d.ID {
				continue
			}
			d.Lines = append(d.Lines, l.DishLineDTO)
			amt, price := decimal.RequireFromString(l.Amount), decimal.RequireFromString(l.Cost)
			if l.Yield {
				d.Editable = false
				cost = cost.Add(price.Div(amt))
			} else {
				cost = cost.Add(price.Mul(amt))
			}
		}
		d.Cost = cost.StringFixed(2)
	}
	if err := db.SelectContext(ctx, &out.Ingredients, `SELECT p.id, p.name, u.abbreviation AS unit, p.cost_price::text AS cost,
		(p.not_for_sale OR p.stock_frozen AND EXISTS (SELECT 1 FROM product_recipes r WHERE r.component_product_id = p.id)) AS ingredient
		FROM products p JOIN units u ON u.id = p.unit_id
		WHERE NOT p.is_service AND p.is_active AND p.merged_into_id IS NULL ORDER BY 5 DESC, p.name`); err != nil {
		return apperr.Internal("failed to read the menu", err)
	}
	return c.JSON(http.StatusOK, out)
}

// DishRequest saves a dish: id 0 = a new one. A line names an ingredient by id, or
// carries New to make one (counted in storage, not for sale) in the same transaction.
type DishRequest struct {
	Name       string            `json:"name"`
	Price      string            `json:"price"`
	CategoryID int64             `json:"categoryId"`
	Lines      []DishLineRequest `json:"lines"`
}

type DishLineRequest struct {
	ProductID int64                 `json:"productId"` // 0 = New
	New       *NewIngredientRequest `json:"new,omitempty"`
	Amount    string                `json:"amount"` // in the ingredient's unit (the screen turns 80 g into 0.08)
}

type NewIngredientRequest struct {
	Name       string `json:"name"`
	UnitID     int64  `json:"unitId"`
	CategoryID int64  `json:"categoryId"`
	Cost       string `json:"cost"`
}

func (h handlers) saveDish(c echo.Context) error {
	id := int64(0)
	if raw := c.Param("id"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return apperr.BadRequest("invalid dish id")
		}
		id = n
	}
	var in DishRequest
	if err := c.Bind(&in); err != nil {
		return apperr.BadRequest("invalid dish")
	}
	saved, err := SaveDish(c.Request().Context(), h.p.core.DB, id, in)
	if err != nil {
		return err
	}
	h.p.core.Audit.Record(c.Request().Context(), middleware.CurrentUserID(c), "update", "product", strconv.FormatInt(saved, 10), "dish saved from Food's Menu")
	return c.JSON(http.StatusOK, map[string]int64{"id": saved})
}

// SaveDish writes the dish, its new ingredients and its recipe in one transaction (FOOD-12).
func SaveDish(ctx context.Context, db *sqlx.DB, id int64, in DishRequest) (int64, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return 0, apperr.Validation("the dish needs a name")
	}
	price, err := decimal.NewFromString(strings.TrimSpace(in.Price))
	if err != nil || price.IsNegative() {
		return 0, apperr.Validation("the price is an amount of zero or more")
	}
	if in.CategoryID <= 0 {
		return 0, apperr.Validation("pick the dish's category")
	}
	amounts := make([]decimal.Decimal, len(in.Lines))
	for i, l := range in.Lines {
		a, err := decimal.NewFromString(strings.TrimSpace(l.Amount))
		a = a.Round(6) // qty_per_unit is numeric(14,6)
		if err != nil || !a.IsPositive() {
			return 0, apperr.Validation("each ingredient needs an amount above zero")
		}
		if (l.ProductID > 0) == (l.New != nil) {
			return 0, apperr.Validation("each line is an ingredient or a new one")
		}
		amounts[i] = a
	}
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, apperr.Internal("failed to save the dish", err)
	}
	defer tx.Rollback()
	repo := recipes.NewRepository(tx)
	if id == 0 {
		var unit int64
		if err := tx.GetContext(ctx, &unit, `SELECT id FROM units ORDER BY is_default DESC, id LIMIT 1`); err != nil {
			return 0, apperr.Internal("failed to save the dish", err)
		}
		id, err = products.CreateTx(ctx, tx, products.CreateInput{Name: name, CategoryID: in.CategoryID, UnitID: unit,
			SellingPrice: price.String(), CostPrice: "0", WholesalePrice: "0", TaxRate: "0", IsService: true})
		if err != nil {
			return 0, err
		}
	} else {
		cs, err := repo.For(ctx, id)
		if err != nil {
			return 0, apperr.Internal("failed to save the dish", err)
		}
		for _, x := range cs {
			if x.YieldUnits.Valid {
				return 0, apperr.Validation(`this dish has a "makes n" line: edit it in Services`)
			}
		}
		if err := products.SetServiceTx(ctx, tx, id, name, price, in.CategoryID); err != nil {
			return 0, err
		}
	}
	cs := make([]recipes.Component, 0, len(in.Lines))
	seen := map[int64]int{}
	for i, l := range in.Lines {
		pid := l.ProductID
		if l.New != nil {
			if strings.TrimSpace(l.New.Name) == "" || l.New.UnitID <= 0 || l.New.CategoryID <= 0 {
				return 0, apperr.Validation("a new ingredient needs a name, a unit and a category")
			}
			pid, err = products.CreateTx(ctx, tx, products.CreateInput{Name: strings.TrimSpace(l.New.Name), CategoryID: l.New.CategoryID,
				UnitID: l.New.UnitID, CostPrice: l.New.Cost, SellingPrice: "0", WholesalePrice: "0", TaxRate: "0", Ingredient: true})
			if err != nil {
				return 0, err
			}
		} else {
			var svc bool
			if err := tx.GetContext(ctx, &svc, `SELECT is_service FROM products WHERE id = $1`, pid); err != nil {
				return 0, apperr.Validation("an ingredient isn't in the shop")
			}
			if svc || pid == id {
				return 0, apperr.Validation("an ingredient is a stocked product, not a dish")
			}
		}
		if j, dup := seen[pid]; dup { // the same ingredient twice: one line, amounts added
			cs[j].QtyPerUnit.Decimal = cs[j].QtyPerUnit.Decimal.Add(amounts[i])
			continue
		}
		seen[pid] = len(cs)
		cs = append(cs, recipes.Component{ComponentProductID: pid, QtyPerUnit: decimal.NewNullDecimal(amounts[i])})
	}
	if err := repo.Replace(ctx, tx, id, cs); err != nil {
		return 0, apperr.Internal("failed to save the recipe", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, apperr.Internal("failed to save the dish", err)
	}
	return id, nil
}
