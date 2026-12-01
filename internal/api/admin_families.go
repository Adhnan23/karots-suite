package api

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"

	"karots-suite/internal/apperr"
	"karots-suite/internal/features/audit"
	"karots-suite/internal/features/families"
	"karots-suite/internal/money"
)

// Product families: one item in many sizes / colours / models (docs/rules/variants.md).
func (h *handlers) registerAdminFamilies(g *echo.Group) {
	g.GET("/families", h.AdminFamilies)
	g.POST("/families", h.AdminFamilyCreate)
	g.POST("/families/group/preview", h.AdminFamilyGroupPreview)
	g.POST("/families/group", h.AdminFamilyGroup)
	g.GET("/families/:id", h.AdminFamily)
	g.PUT("/families/:id", h.AdminFamilyUpdate)
	g.POST("/families/:id/levels", h.AdminFamilyLevelAdd)
	g.DELETE("/families/:id/levels/:lid", h.AdminFamilyLevelRemove)
	g.PUT("/families/:id/levels/:lid/values", h.AdminFamilyValues)
	g.PUT("/families/:id/levels/:lid/skips", h.AdminFamilySkips)
	g.POST("/products/:id/leave-family", h.AdminProductLeaveFamily)
	g.PUT("/products/:id/family-own", h.AdminProductFamilyOwn)
}

func (h *handlers) familyInput(r FamilyRequest) (families.Input, error) {
	if r.Picture != "" && !productPicture.MatchString(r.Picture) {
		return families.Input{}, apperr.Validation("that picture wasn't uploaded here")
	}
	in := families.Input{Name: r.Name, CategoryID: r.CategoryID, UnitID: r.UnitID, TaxRate: r.TaxRate,
		HasExpiry: r.HasExpiry, TrackSerial: r.TrackSerial, WarrantyMonths: r.WarrantyMonths, Picture: r.Picture,
		Selling: r.SellingPrice, Wholesale: r.WholesalePrice, Cost: r.CostPrice, Barcode: r.Barcode, RepriceStock: r.RepriceStock}
	if r.SupplierID > 0 {
		in.SupplierID = &r.SupplierID
	}
	for _, l := range r.Levels {
		li := families.LevelInput{Name: l.Name, Values: l.Values, Prices: l.Prices, Whole: l.Whole, Costs: l.Costs}
		for _, o := range l.Own {
			li.Own = append(li.Own, families.OwnInput{Parent: o.Parent, Skip: o.Skip, Values: o.Values, Prices: o.Prices, Whole: o.Whole, Costs: o.Costs})
		}
		in.Levels = append(in.Levels, li)
	}
	return in, nil
}

func (h *handlers) AdminFamilies(c echo.Context) error {
	rows, err := h.t.families.List(c.Request().Context())
	if err != nil {
		return err
	}
	out := make([]FamilySummary, len(rows))
	for i, r := range rows {
		out[i] = FamilySummary{ID: r.ID, Name: r.Name, Variants: r.Variants, Stock: money.Qty(r.Stock)}
	}
	return c.JSON(http.StatusOK, out)
}

func (h *handlers) AdminFamily(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	f, err := h.t.families.Get(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, h.familyDetail(f))
}

func (h *handlers) familyDetail(f *families.Family) FamilyDetail {
	d := FamilyDetail{ID: f.ID, Name: f.Name, CategoryID: f.CategoryID, UnitID: f.UnitID, TaxRate: f.TaxRate.String(),
		HasExpiry: f.HasExpiry, TrackSerial: f.TrackSerial, WarrantyMonths: f.WarrantyMonths, Picture: f.Picture,
		PictureMissing: h.pictureMissing(f.Picture), SellingPrice: dec2(f.Selling), WholesalePrice: dec2(f.Wholesale),
		CostPrice: f.Cost.String(), Barcode: strOr(f.Barcode), Levels: []FamilyLevel{}, Variants: []FamilyVariant{}}
	if f.SupplierID != nil {
		d.SupplierID = *f.SupplierID
	}
	for _, l := range f.Levels {
		fl := FamilyLevel{ID: l.ID, Name: l.Name, Position: l.Position, Values: []FamilyValue{}, Skips: []FamilySkip{}}
		for _, k := range l.Skips {
			fl.Skips = append(fl.Skips, FamilySkip{ParentID: k.Parent, ValueID: k.Value})
		}
		for _, v := range l.Values {
			fl.Values = append(fl.Values, FamilyValue{ID: v.ID, ParentID: v.Parent, Text: v.Text, Price: optDec(v.Price, dec2), Whole: optDec(v.Whole, dec2),
				Cost: optDec(v.Cost, func(d decimal.Decimal) string { return d.String() })})
		}
		d.Levels = append(d.Levels, fl)
	}
	for _, v := range f.Variants {
		d.Variants = append(d.Variants, FamilyVariant{ProductID: v.ProductID, Name: v.Name, Values: v.Values, ValueIDs: v.ValueIDs,
			Barcode: strOr(v.Barcode), SellingPrice: dec2(v.Selling), WholesalePrice: dec2(v.Wholesale), CostPrice: v.Cost.String(),
			OwnPrice: v.OwnPrice, OwnPicture: v.OwnPicture, Picture: v.Picture, Active: v.Active, Stock: money.Qty(v.Stock)})
	}
	return d
}

// respondFamily answers a change with the family as it is now.
func (h *handlers) respondFamily(c echo.Context, status int, id int64, action, detail string) error {
	h.audit(c, action, "product_family", strconv.FormatInt(id, 10), detail)
	f, err := h.t.families.Get(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(status, h.familyDetail(f))
}

func (h *handlers) AdminFamilyCreate(c echo.Context) error {
	var req FamilyRequest
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}
	in, err := h.familyInput(req)
	if err != nil {
		return err
	}
	id, err := h.t.families.Create(c.Request().Context(), in)
	if err != nil {
		return err
	}
	return h.respondFamily(c, http.StatusCreated, id, audit.ActionCreate, "made family "+req.Name)
}

func (h *handlers) AdminFamilyUpdate(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req FamilyRequest
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}
	in, err := h.familyInput(req)
	if err != nil {
		return err
	}
	if err := h.t.families.Update(c.Request().Context(), id, in); err != nil {
		return err
	}
	return h.respondFamily(c, http.StatusOK, id, audit.ActionUpdate, "updated family "+req.Name)
}

func (h *handlers) AdminFamilyLevelAdd(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req FamilyLevelAdd
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}
	if err := h.t.families.AddLevel(c.Request().Context(), id, req.Name, req.Value); err != nil {
		return err
	}
	return h.respondFamily(c, http.StatusOK, id, audit.ActionUpdate, "added level "+req.Name)
}

func (h *handlers) AdminFamilyLevelRemove(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	lid, err := strconv.ParseInt(c.Param("lid"), 10, 64)
	if err != nil {
		return apperr.BadRequest("invalid level")
	}
	if err := h.t.families.RemoveLevel(c.Request().Context(), id, lid); err != nil {
		return err
	}
	return h.respondFamily(c, http.StatusOK, id, audit.ActionUpdate, "removed a level")
}

func (h *handlers) AdminFamilyValues(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	lid, err := strconv.ParseInt(c.Param("lid"), 10, 64)
	if err != nil {
		return apperr.BadRequest("invalid level")
	}
	var req FamilyValuesRequest
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}
	var parent *int64
	if req.ParentID > 0 {
		parent = &req.ParentID
	}
	edits := make([]families.ValueEdit, len(req.Values))
	for i, v := range req.Values {
		edits[i] = families.ValueEdit{ID: v.ID, Text: v.Text, Price: v.Price, Whole: v.Whole, Cost: v.Cost}
	}
	if err := h.t.families.SetValues(c.Request().Context(), id, lid, parent, edits); err != nil {
		return err
	}
	return h.respondFamily(c, http.StatusOK, id, audit.ActionUpdate, "changed values")
}

func (h *handlers) groupInput(c echo.Context) (families.GroupInput, error) {
	var req FamilyGroupRequest
	if err := c.Bind(&req); err != nil {
		return families.GroupInput{}, apperr.BadRequest("invalid request body")
	}
	in, err := h.familyInput(req.Family)
	if err != nil {
		return families.GroupInput{}, err
	}
	g := families.GroupInput{Input: in, LevelNames: req.LevelNames}
	for _, m := range req.Members {
		g.Members = append(g.Members, families.Member{ProductID: m.ProductID, Values: m.Values})
	}
	return g, nil
}

func (h *handlers) AdminFamilyGroupPreview(c echo.Context) error {
	in, err := h.groupInput(c)
	if err != nil {
		return err
	}
	p, err := h.t.families.GroupPreview(c.Request().Context(), in)
	if err != nil {
		return err
	}
	out := FamilyPreview{Members: []FamilyMemberChange{}, Refused: []FamilyRefused{}, New: append([]string{}, p.New...)}
	for _, m := range p.Members {
		out.Members = append(out.Members, FamilyMemberChange{ProductID: m.ProductID, Name: m.Name, NewName: m.NewName, OwnPrice: m.OwnPrice, Changes: append([]string{}, m.Changes...)})
	}
	for _, r := range p.Refused {
		out.Refused = append(out.Refused, FamilyRefused{ProductID: r.ProductID, Name: r.Name, Why: r.Why})
	}
	return c.JSON(http.StatusOK, out)
}

func (h *handlers) AdminFamilyGroup(c echo.Context) error {
	in, err := h.groupInput(c)
	if err != nil {
		return err
	}
	id, err := h.t.families.Group(c.Request().Context(), in)
	if err != nil {
		return err
	}
	return h.respondFamily(c, http.StatusCreated, id, audit.ActionCreate, "made family "+in.Name+" from products")
}

func (h *handlers) AdminProductLeaveFamily(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	if err := h.t.families.Leave(c.Request().Context(), id); err != nil {
		return err
	}
	h.audit(c, audit.ActionUpdate, "product", strconv.FormatInt(id, 10), "left its family")
	return c.NoContent(http.StatusNoContent)
}

func (h *handlers) AdminProductFamilyOwn(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req VariantOwnRequest
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}
	if err := h.t.families.SetOwn(c.Request().Context(), id, req.Price, req.Picture); err != nil {
		return err
	}
	h.audit(c, audit.ActionUpdate, "product", strconv.FormatInt(id, 10), "own price / picture switched")
	return c.NoContent(http.StatusNoContent)
}

// optDec writes an optional amount ("" = none).
func optDec(d *decimal.Decimal, f func(decimal.Decimal) string) string {
	if d == nil {
		return ""
	}
	return f(*d)
}

func (h *handlers) AdminFamilySkips(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	lid, err := strconv.ParseInt(c.Param("lid"), 10, 64)
	if err != nil {
		return apperr.BadRequest("invalid level")
	}
	var req FamilySkipsRequest
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}
	if err := h.t.families.SetSkips(c.Request().Context(), id, lid, req.ParentID, req.ValueIDs); err != nil {
		return err
	}
	return h.respondFamily(c, http.StatusOK, id, audit.ActionUpdate, "changed which values a parent has")
}
