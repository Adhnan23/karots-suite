package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"karots-suite/internal/features/products"
)

// foldFamilies puts a family's variants under one family card (VAR-18): search
// shows the family, unless the words typed also match its values and narrow it to
// 3 variants or fewer — then those variants show ("case s22 black"). values holds
// each row's variant values; nil (a menu card) always folds two or more.
func foldFamilies(rows []TillProduct, values map[int64][]string, query string) []TillProduct {
	toks := strings.Fields(strings.ToLower(query))
	count := map[int64]int{}
	hit := map[int64]bool{}
	for _, r := range rows {
		if r.FamilyID == 0 {
			continue
		}
		count[r.FamilyID]++
		for _, v := range values[r.ID] {
			for _, t := range toks {
				if strings.HasPrefix(strings.ToLower(v), t) {
					hit[r.FamilyID] = true
				}
			}
		}
	}
	keep := func(f int64) bool {
		if values == nil {
			return count[f] < 2
		}
		return hit[f] && count[f] <= 3
	}
	out := make([]TillProduct, 0, len(rows))
	seen := map[int64]bool{}
	for _, r := range rows {
		if r.FamilyID == 0 || keep(r.FamilyID) {
			out = append(out, r)
			continue
		}
		if seen[r.FamilyID] {
			continue
		}
		seen[r.FamilyID] = true
		out = append(out, TillProduct{ID: -r.FamilyID, FamilyID: r.FamilyID, IsFamily: true, Name: r.Name, Emoji: r.Emoji,
			UnitAbbr: r.UnitAbbr, UnitAllowDecimal: r.UnitAllowDecimal, Badges: []string{}, Packs: []TillPack{}})
	}
	return out
}

// fillFamilies gives each family card its name, price, picture and stock.
func (h *handlers) fillFamilies(ctx context.Context, rows []TillProduct) ([]TillProduct, error) {
	var ids []int64
	for _, r := range rows {
		if r.IsFamily {
			ids = append(ids, r.FamilyID)
		}
	}
	if len(ids) == 0 {
		return rows, nil
	}
	tiles, err := h.t.families.Tiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i, r := range rows {
		if t, ok := tiles[r.FamilyID]; ok && r.IsFamily {
			rows[i].Name, rows[i].SellingPrice, rows[i].WholesalePrice = t.Name, dec2(t.Selling), dec2(t.Whole)
			rows[i].Picture, rows[i].StockQty, rows[i].Barcode = t.Picture, t.Stock.String(), strOr(t.Barcode)
		}
	}
	return rows, nil
}

// TillFamily is the picker (VAR-18): levels and every live variant as a till product.
func (h *handlers) TillFamily(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx := c.Request().Context()
	f, err := h.t.families.Get(ctx, id)
	if err != nil {
		return err
	}
	var ids []int64
	vals := map[int64][]int64{}
	for _, v := range f.Variants {
		if v.Active {
			ids = append(ids, v.ProductID)
			vals[v.ProductID] = v.ValueIDs
		}
	}
	rows, err := h.t.products.ByIDs(ctx, ids)
	if err != nil {
		return err
	}
	products.Decorate(ctx, rows)
	tp := h.withPacks(ctx, tillProducts(rows))
	out := TillFamily{ID: f.ID, Name: f.Name, Levels: h.familyDetail(f).Levels, Variants: make([]TillVariant, 0, len(tp))}
	for _, p := range tp {
		out.Variants = append(out.Variants, TillVariant{ValueIDs: vals[p.ID], Product: p})
	}
	return c.JSON(http.StatusOK, out)
}
