package api

import (
	"net/http"

	"karots-suite/internal/apperr"
	"karots-suite/internal/features/auth"
	"karots-suite/internal/features/settings"
	"karots-suite/internal/middleware"

	"github.com/labstack/echo/v4"
)

// registerAdminProductForm: the shop's product form (FORM-1) — anyone on the
// back office reads it, only the admin changes it.
func (h *handlers) registerAdminProductForm(g *echo.Group) {
	g.GET("/product-form", h.AdminProductForm)
	g.PUT("/product-form", h.AdminProductFormSave, middleware.RequireRole(auth.RoleAdmin))
}

func productFormDTO(f settings.ProductForm) ProductFormSettings {
	d := f.Defaults
	return ProductFormSettings{Hidden: f.Hidden, Defaults: ProductFormDefaults{
		TaxRate: d.TaxRate, SupplierID: d.SupplierID, ReorderAuto: d.ReorderAuto == nil || *d.ReorderAuto, ReorderLevel: d.ReorderLevel,
		TrackSerial: d.TrackSerial, WarrantyMonths: d.WarrantyMonths, NotForSale: d.NotForSale,
	}}
}

func (h *handlers) AdminProductForm(c echo.Context) error {
	f, err := h.d.Settings.ProductForm(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, productFormDTO(f))
}

func (h *handlers) AdminProductFormSave(c echo.Context) error {
	var req ProductFormSettings
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}
	d := req.Defaults
	auto := d.ReorderAuto
	f, err := h.d.Settings.SetProductForm(c.Request().Context(), settings.ProductForm{Hidden: req.Hidden, Defaults: settings.ProductDefaults{
		TaxRate: d.TaxRate, SupplierID: d.SupplierID, ReorderAuto: &auto, ReorderLevel: d.ReorderLevel,
		TrackSerial: d.TrackSerial, WarrantyMonths: d.WarrantyMonths, NotForSale: d.NotForSale,
	}})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, productFormDTO(f))
}
