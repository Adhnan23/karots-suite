package api

import (
	"net/http"
	"strings"

	"karots-suite/internal/features/settings"
	"karots-suite/internal/middleware"
	"karots-suite/internal/plugin"

	"github.com/labstack/echo/v4"
)

// appearanceOf maps the forked settings columns to the API shape. Skin holds
// the chosen palette (studio/night) directly now; a brand override is
// independent of which palette is picked, so it always round-trips.
func appearanceOf(s *settings.Settings) Appearance {
	return Appearance{
		Palette:         settings.ValidSkin(s.Skin),
		BrandColor:      s.SkinCustom,
		Radius:          s.SkinRadius,
		ReceiptStyle:    settings.ValidReceiptStyle(s.ReceiptStyle),
		ReceiptTextSize: settings.ValidReceiptTextSize(s.ReceiptTextSize),
		LabelStyles:     labelStylesOf(s),
	}
}

// labelStylesOf is the saved label styles, never null in JSON.
func labelStylesOf(s *settings.Settings) map[string]string {
	if s.LabelStyles == nil {
		return map[string]string{}
	}
	return s.LabelStyles
}

// Me is the SPA's boot call. JWT only — it must answer while locked or forced to
// change PIN, so the SPA can route to /lock or /account/pin.
func (h *handlers) Me(c echo.Context) error {
	ctx := c.Request().Context()
	me := Me{
		User: SessionUser{ID: middleware.CurrentUserID(c), Name: middleware.CurrentUserName(c), Role: middleware.CurrentRole(c), SendsToCashier: middleware.SendsToCashier(c)},
		Flags: Flags{
			CanHandleSuppliers: middleware.CanHandleSuppliers(c),
			CanManageCredit:    middleware.CanManageCredit(c),
			CanSeeCost:         middleware.CanSeeCost(c),
			CanSeeLowStock:     middleware.CanSeeLowStock(c),
			CanExitKiosk:       middleware.CanExitKioskCtx(ctx),
			IsSystem:           middleware.IsSystemUserCtx(ctx),
			MayUseShelf:        middleware.MayUseShelf(middleware.CurrentRole(c), middleware.CanUseShelf(c)),
			BlindClose:         middleware.BlindClose(c),
		},
		Locked:        middleware.IsLocked(c),
		MovedTo:       movedTo(c),
		MustChangePin: middleware.MustChangePin(c),
		Plugins:       []string{},
	}
	for _, p := range plugin.All() {
		me.Plugins = append(me.Plugins, p.Key())
	}
	st, err := h.d.Settings.Get(ctx)
	if err != nil {
		return err
	}
	me.ShopName, me.LockTimeoutMinutes, me.StockTakeEnabled, me.Appearance = st.ShopName, st.LockTimeoutMinutes, st.StockTakeEnabled, appearanceOf(st)
	// Registered with its number = tax is charged (sales.TaxOnSQL); the Tax report and hints follow it.
	me.TaxRegistered = st.TaxRegistered && st.TaxRegNo != nil && strings.TrimSpace(*st.TaxRegNo) != ""
	return c.JSON(http.StatusOK, me)
}
