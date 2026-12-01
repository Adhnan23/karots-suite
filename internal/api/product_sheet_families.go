package api

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"karots-suite/internal/db"
	"karots-suite/internal/features/families"
	"karots-suite/internal/features/products"
)

// A products sheet's families (VAR-21): each variant is a row, with its family's
// name and its options ("Model: S22 | Colour: Black"), so a sheet comes back as
// the same families.

// optionsCell writes a variant's options.
func optionsCell(levels, values []string) string {
	parts := make([]string, 0, len(values))
	for i, v := range values {
		name := ""
		if i < len(levels) {
			name = levels[i]
		}
		parts = append(parts, name+": "+v)
	}
	return strings.Join(parts, " | ")
}

// parseOptions reads "Model: S22 | Colour: Black" into level names and values.
func parseOptions(s string) (levels, values []string, err error) {
	for _, part := range strings.Split(s, "|") {
		name, val, ok := strings.Cut(part, ":")
		name, val = strings.TrimSpace(name), strings.TrimSpace(val)
		if !ok || name == "" || val == "" {
			return nil, nil, fmt.Errorf("options '%s' should read like 'Size: M | Colour: Red'", strings.TrimSpace(s))
		}
		levels, values = append(levels, name), append(values, val)
	}
	return levels, values, nil
}

type sheetFamily struct {
	name    string
	levels  []string
	members []families.Member
	lines   []int
}

// sheetFamilies gathers the rows that name a family, in the order first seen.
type sheetFamilies struct {
	by    map[string]*sheetFamily
	order []string
}

func (s *sheetFamilies) add(line int, productID int64, family, options string) error {
	family = strings.Join(strings.Fields(family), " ")
	if family == "" {
		return nil
	}
	if strings.TrimSpace(options) == "" {
		return fmt.Errorf("it names the family %s but has no options (Size: M | Colour: Red)", family)
	}
	levels, values, err := parseOptions(options)
	if err != nil {
		return err
	}
	key := strings.ToLower(family)
	f := s.by[key]
	if f == nil {
		if s.by == nil {
			s.by = map[string]*sheetFamily{}
		}
		f = &sheetFamily{name: family, levels: levels}
		s.by[key] = f
		s.order = append(s.order, key)
	}
	if !strings.EqualFold(strings.Join(levels, "|"), strings.Join(f.levels, "|")) {
		return fmt.Errorf("its options name %s, but %s's first row named %s", strings.Join(levels, ", "), family, strings.Join(f.levels, ", "))
	}
	f.members = append(f.members, families.Member{ProductID: productID, Values: values})
	f.lines = append(f.lines, line)
	return nil
}

// apply makes each new family from its rows (Make a family, VAR-14), inside the
// import's transaction. A family that already exists isn't changed by a sheet:
// its rows must already be in it, else the line says so.
func (h *handlers) applySheetFamilies(ctx context.Context, fs *sheetFamilies, res *EntityImportResult) {
	q := db.TxFrom(ctx)
	note := func(line int, msg string) { res.Notes = append(res.Notes, fmt.Sprintf("Line %d: %s", line, msg)) }
	for _, key := range fs.order {
		f := fs.by[key]
		var existing int64
		_ = q.GetContext(ctx, &existing, `SELECT id FROM product_families WHERE lower(name) = $1 ORDER BY id LIMIT 1`, key)
		if existing > 0 {
			for i, m := range f.members {
				var in *int64
				_ = q.GetContext(ctx, &in, `SELECT family_id FROM products WHERE id = $1`, m.ProductID)
				if in == nil || *in != existing {
					note(f.lines[i], "it isn't in the family "+f.name+" — add it there on the Products page (a sheet makes new families only)")
				}
			}
			continue
		}
		in, err := familyFromRows(ctx, f)
		if err == nil {
			_, err = h.t.families.Group(ctx, families.GroupInput{Input: in, LevelNames: f.levels, Members: f.members})
		}
		if err != nil {
			note(f.lines[0], "the family "+f.name+" wasn't made: "+importErrMsg(err))
			continue
		}
		res.Notes = append(res.Notes, fmt.Sprintf("Family %s: %d variants", f.name, len(f.members)))
	}
}

// familyFromRows takes the family's settings from its first row's product, and its
// price from the price most of its rows have (the others keep theirs, VAR-14).
func familyFromRows(ctx context.Context, f *sheetFamily) (families.Input, error) {
	repo := products.NewRepository(db.TxFrom(ctx))
	count := map[string]int{}
	var first *products.Product
	for _, m := range f.members {
		p, err := repo.FindByID(ctx, m.ProductID)
		if err != nil {
			return families.Input{}, err
		}
		if first == nil {
			first = p
		}
		count[p.SellingPrice.String()+"/"+p.WholesalePrice.String()]++
	}
	prices := make([]string, 0, len(count))
	for k := range count {
		prices = append(prices, k)
	}
	sort.Slice(prices, func(i, j int) bool {
		return count[prices[i]] > count[prices[j]] || count[prices[i]] == count[prices[j]] && prices[i] < prices[j]
	})
	selling, whole, _ := strings.Cut(prices[0], "/")
	in := families.Input{Name: f.name, CategoryID: first.CategoryID, UnitID: first.UnitID, TaxRate: first.TaxRate.String(),
		SupplierID: first.PreferredSupplierID, HasExpiry: first.HasExpiry, TrackSerial: first.TrackSerial, WarrantyMonths: first.WarrantyMonths,
		Picture: first.PictureURL, Selling: selling, Wholesale: whole, Cost: first.CostPrice.String()}
	return in, nil
}
