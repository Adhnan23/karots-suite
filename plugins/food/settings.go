package food

import (
	"net/http"

	"karots-suite/internal/apperr"
	"karots-suite/internal/features/auth"
	"karots-suite/internal/middleware"

	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
)

type handlers struct{ p *Plugin }

// SettingsDTO is Food's settings (mirrored in web/src/plugins/food/types.ts).
type SettingsDTO struct {
	ToleranceRatio   string `json:"toleranceRatio" db:"tolerance"` // "0.05" = 5%
	ReviewKind       string `json:"reviewKind" db:"review_kind"`   // week | month
	MarketSupplierID int64  `json:"marketSupplierId" db:"market"`  // 0 = not made yet
	Detailed         bool   `json:"detailed" db:"detailed"`        // recipes, checks, reviews, Swap (FOOD-14)
}

func (h handlers) settings(c echo.Context) error {
	var s SettingsDTO
	if err := h.p.core.DB.GetContext(c.Request().Context(), &s, `SELECT tolerance::text AS tolerance, review_kind,
		COALESCE(market_supplier_id, 0) AS market, detailed FROM food_settings WHERE id = 1`); err != nil {
		return apperr.Internal("failed to read Food's settings", err)
	}
	return c.JSON(http.StatusOK, s)
}

func (h handlers) saveSettings(c echo.Context) error {
	if middleware.CurrentRole(c) != auth.RoleAdmin {
		return apperr.Forbidden("only an admin changes Food's settings")
	}
	var in SettingsDTO
	if err := c.Bind(&in); err != nil {
		return apperr.BadRequest("invalid settings")
	}
	tol, err := decimal.NewFromString(in.ToleranceRatio)
	if err != nil || !tol.IsPositive() || tol.GreaterThanOrEqual(decimal.NewFromInt(1)) {
		return apperr.Validation("the tolerance is a share between 0 and 1, such as 0.05")
	}
	if in.ReviewKind != "week" && in.ReviewKind != "month" {
		return apperr.Validation("a review is a week or a month")
	}
	var market *int64
	if in.MarketSupplierID > 0 {
		market = &in.MarketSupplierID
	}
	if _, err := h.p.core.DB.ExecContext(c.Request().Context(), `UPDATE food_settings SET tolerance = $1, review_kind = $2,
		market_supplier_id = $3, detailed = $4 WHERE id = 1`, tol, in.ReviewKind, market, in.Detailed); err != nil {
		return apperr.Internal("failed to save Food's settings", err)
	}
	return h.settings(c)
}
