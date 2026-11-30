package food

import (
	"net/http"

	"karots-suite/internal/apperr"

	"github.com/labstack/echo/v4"
)

// KitchenDTO is what the kitchen screens read (To the kitchen, Market buy,
// Kitchen setup): every kitchen item (set up, or used in a recipe) with what's in storage, the
// services sold with no recipe, and the Market supplier (0 = not made yet).
type KitchenDTO struct {
	Ingredients      []KitchenItemDTO `json:"ingredients"`
	NoRecipe         []KitchenItemDTO `json:"noRecipe"`
	MarketSupplierID int64            `json:"marketSupplierId"`
	Detailed         bool             `json:"detailed"`  // Detailed kitchen is on (FOOD-14)
	LastCount        string           `json:"lastCount"` // the last count's day, "" = never counted (FOOD-15)
}

type KitchenItemDTO struct {
	ID     int64  `json:"id" db:"id"`
	Name   string `json:"name" db:"name"`
	Unit   string `json:"unit" db:"unit"`
	Stock  string `json:"stock" db:"stock"` // counted in storage
	Frozen bool   `json:"frozen" db:"frozen"`
	Sold   bool   `json:"sold" db:"sold"` // still offered at the till (not marked not for sale, SALE-57)
}

func (h handlers) kitchen(c echo.Context) error {
	ctx := c.Request().Context()
	db := h.p.core.DB
	out := KitchenDTO{Ingredients: []KitchenItemDTO{}, NoRecipe: []KitchenItemDTO{}}
	const cols = `p.id, p.name, u.abbreviation AS unit, p.stock_frozen AS frozen, NOT p.not_for_sale AS sold,
		COALESCE((SELECT SUM(s.quantity) FROM stock s WHERE s.product_id = p.id), 0)::text AS stock
		FROM products p JOIN units u ON u.id = p.unit_id WHERE p.is_active AND p.merged_into_id IS NULL`
	if err := db.SelectContext(ctx, &out.Ingredients, `SELECT `+cols+`
		AND (p.stock_frozen AND p.not_for_sale OR EXISTS (SELECT 1 FROM product_recipes r WHERE r.component_product_id = p.id))
		ORDER BY p.name`); err != nil {
		return apperr.Internal("failed to read the kitchen", err)
	}
	if err := db.SelectContext(ctx, &out.NoRecipe, `SELECT `+cols+` AND p.is_service AND NOT p.pass_through
		AND NOT EXISTS (SELECT 1 FROM product_recipes r WHERE r.product_id = p.id) ORDER BY p.name`); err != nil {
		return apperr.Internal("failed to read the kitchen", err)
	}
	if err := db.QueryRowxContext(ctx, `SELECT COALESCE(market_supplier_id, 0), detailed FROM food_settings WHERE id = 1`).Scan(&out.MarketSupplierID, &out.Detailed); err != nil {
		return apperr.Internal("failed to read the kitchen", err)
	}
	if err := db.GetContext(ctx, &out.LastCount, `SELECT COALESCE(MAX(day)::text, '') FROM food_counts`); err != nil {
		return apperr.Internal("failed to read the kitchen", err)
	}
	return c.JSON(http.StatusOK, out)
}
