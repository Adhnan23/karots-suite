package battle

import (
	"fmt"
	"strings"
	"testing"

	"karots-suite/internal/ledgercheck/ltest"
)

type famDetail struct {
	ID       int64
	Levels   []struct{ ID int64 }
	Variants []struct {
		ProductID    int64
		Name         string
		SellingPrice string
		OwnPrice     bool
	}
}

// phoneCase makes Phone case: Model S21, S22; Colour Black, Blue (1500).
func (s *shop) phoneCase(t *testing.T) famDetail {
	t.Helper()
	var f famDetail
	s.must(t, s.admin.Do("POST", "/api/v1/admin/families", map[string]any{
		"name": "Phone case", "categoryId": s.cat, "unitId": s.unitPcs, "sellingPrice": "1500", "costPrice": "900",
		"levels": []map[string]any{{"name": "Model", "values": []string{"S21", "S22"}}, {"name": "Colour", "values": []string{"Black", "Blue"}}},
	}, &f))
	return f
}

func (f famDetail) variant(t *testing.T, name string) int64 {
	t.Helper()
	for _, v := range f.Variants {
		if v.Name == name {
			return v.ProductID
		}
	}
	t.Fatalf("no variant %s in %+v", name, f.Variants)
	return 0
}

// VAR-1, VAR-8: a family made through the API is four real products that sell and
// return like any other; the auditor stays clean.
func TestVAR1_FamilySellsLikeProducts(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	f := s.phoneCase(t)
	if len(f.Variants) != 4 {
		t.Fatalf("VAR-1: %d variants", len(f.Variants))
	}
	blue := f.variant(t, "Phone case S22 Blue")
	sup := s.newSup(t, "Case Co", "")
	s.mustDeliver(t, sup, []sl{{"productId": blue, "quantity": "3", "costPrice": "900"}}, nil)
	s.open(t, s.till1)
	r := s.sell(t, s.till1, "0", []line{{"productId": blue, "quantity": "1"}}, cash("1500"))
	s.giveBack(t, s.till1, r.ID, s.sale(t, s.till1, r.ID).Lines[0].ID, "1")
	s.audit(t)
}

// VAR-17: a delivery's new selling price for a variant on the family price asks —
// "family" moves the family price; without it the variant gets its own.
func TestVAR17_DeliveryPrice(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	f := s.phoneCase(t)
	sup := s.newSup(t, "Case Co", "")
	s21b := f.variant(t, "Phone case S21 Black")
	s22b := f.variant(t, "Phone case S22 Blue")
	s.mustDeliver(t, sup, []sl{{"productId": s21b, "quantity": "2", "costPrice": "950", "sellingPrice": "1700", "priceFor": "family"}}, nil)
	price := func(id int64) (string, bool) {
		var p string
		var own bool
		s.must(t, s.db.QueryRow(`SELECT selling_price::text, own_price FROM products WHERE id = $1`, id).Scan(&p, &own))
		return p, own
	}
	if p, own := price(s22b); p != "1700.00" || own {
		t.Fatalf("VAR-17: whole family left S22 Blue at %s (own %v)", p, own)
	}
	s.mustDeliver(t, sup, []sl{{"productId": s22b, "quantity": "1", "costPrice": "950", "sellingPrice": "1800"}}, nil)
	if p, own := price(s22b); p != "1800.00" || !own {
		t.Fatalf("VAR-17: only this one gave %s (own %v)", p, own)
	}
	if p, _ := price(s21b); p != "1700.00" {
		t.Fatalf("VAR-17: only S22 Blue moved S21 Black to %s", p)
	}
	var cost string
	s.must(t, s.db.QueryRow(`SELECT cost_price::text FROM product_families WHERE id = $1`, f.ID).Scan(&cost))
	if cost != "900.0000" {
		t.Fatalf("VAR-6: a delivery changed the family cost to %s", cost)
	}
	s.audit(t)
}

// VAR-17: "whole family" on one line of a bill, while other variants of that family
// on the same bill still show the old price (the Sell box filled in): they follow the
// new family price, whichever order the lines come in — never their own at the old one.
func TestVAR17_SameBillOldPricesFollow(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	f := s.phoneCase(t)
	sup := s.newSup(t, "Case Co", "")
	s21b, s22b, s21u := f.variant(t, "Phone case S21 Black"), f.variant(t, "Phone case S22 Blue"), f.variant(t, "Phone case S21 Blue")
	s.mustDeliver(t, sup, []sl{
		{"productId": s22b, "quantity": "1", "costPrice": "900", "sellingPrice": "1500"},
		{"productId": s21b, "quantity": "1", "costPrice": "900", "sellingPrice": "1600", "priceFor": "family"},
		{"productId": s21u, "quantity": "1", "costPrice": "900", "sellingPrice": "1500"},
	}, nil)
	for _, id := range []int64{s21b, s22b, s21u} {
		var p string
		var own bool
		s.must(t, s.db.QueryRow(`SELECT selling_price::text, own_price FROM products WHERE id = $1`, id).Scan(&p, &own))
		if p != "1600.00" || own {
			t.Fatalf("VAR-17: product %d at %s (own %v), want the family's 1600", id, p, own)
		}
	}
	s.audit(t)
}

// VAR-9: a family's barcode can't be a product's, and a product's can't be the family's.
func TestVAR9_FamilyBarcodeOneOwner(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	f := s.phoneCase(t)
	code := "PLAIN-1"
	s.must(t, s.admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/barcodes", s.prod["plain"]), map[string]any{"barcode": code, "source": "form"}, nil))
	body := map[string]any{"name": "Phone case", "categoryId": s.cat, "unitId": s.unitPcs, "sellingPrice": "1500", "barcode": code}
	s.mustRefuse(t, "a family barcode that is a product's", s.admin.Do("PUT", fmt.Sprintf("/api/v1/admin/families/%d", f.ID), body, nil))
	body["barcode"] = "FAM-1"
	s.must(t, s.admin.Do("PUT", fmt.Sprintf("/api/v1/admin/families/%d", f.ID), body, nil))
	s.mustRefuse(t, "a product barcode that is a family's",
		s.admin.Do("POST", fmt.Sprintf("/api/v1/admin/products/%d/barcodes", f.Variants[0].ProductID), map[string]any{"barcode": "FAM-1", "source": "form"}, nil))
	// The code typed or scanned into a search that knows families finds the family.
	var page struct {
		Items []struct {
			ID       int64
			IsFamily bool
		}
	}
	s.must(t, s.till1.Do("GET", "/api/v1/till/products?search=FAM-1&families=1", nil, &page))
	if len(page.Items) == 0 || !page.Items[0].IsFamily || page.Items[0].ID != -f.ID {
		t.Fatalf("VAR-9: searching the family barcode found %+v", page.Items)
	}
	s.audit(t)
}

// Families are the back office's: a cashier can't make one.
func TestVAR_CashierCantMakeFamilies(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	s.mustRefuse(t, "a cashier making a family", s.till1.Do("POST", "/api/v1/admin/families", map[string]any{"name": "X"}, nil))
}

// VAR-14 through the API: the preview's lists are lists (never null — the screen
// reads them), then the save keeps the products and their history.
func TestVAR14_MakeAFamilyAPI(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	var ids []int64
	for _, n := range []string{"Tape Red", "Tape Blue"} {
		var p struct{ ID int64 }
		s.must(t, s.admin.Do("POST", "/api/v1/admin/products", map[string]any{"name": n, "categoryId": s.cat, "unitId": s.unitPcs, "sellingPrice": "120", "costPrice": "80"}, &p))
		ids = append(ids, p.ID)
	}
	body := map[string]any{
		"family":     map[string]any{"name": "Tape", "categoryId": s.cat, "unitId": s.unitPcs, "sellingPrice": "120"},
		"levelNames": []string{"Colour"},
		"members":    []map[string]any{{"productId": ids[0], "values": []string{"Red"}}, {"productId": ids[1], "values": []string{"Blue"}}},
	}
	var raw map[string]any
	s.must(t, s.admin.Do("POST", "/api/v1/admin/families/group/preview", body, &raw))
	for _, k := range []string{"members", "refused", "new"} {
		if _, ok := raw[k].([]any); !ok {
			t.Fatalf("VAR-14: preview %s is %v, want a list", k, raw[k])
		}
	}
	for _, m := range raw["members"].([]any) {
		if _, ok := m.(map[string]any)["changes"].([]any); !ok {
			t.Fatalf("VAR-14: a member's changes is %v, want a list", m)
		}
	}
	var f famDetail
	s.must(t, s.admin.Do("POST", "/api/v1/admin/families/group", body, &f))
	if len(f.Variants) != 2 || f.variant(t, "Tape Red") != ids[0] {
		t.Fatalf("VAR-14: %+v", f.Variants)
	}
	s.audit(t)
}

// familyShape is a family as a sheet should bring it back: names, levels, values
// (shared or whose own), each variant's name and own price.
func (s *shop) familyShape(t *testing.T, name string) []string {
	t.Helper()
	var out []string
	s.must(t, s.db.Select(&out, `
		SELECT 'level ' || l.position || ' ' || l.name || ': ' || string_agg(v.value || COALESCE(' of ' || pv.value, ''), ', ' ORDER BY v.value || COALESCE(pv.value, ''))
		FROM product_families f JOIN family_levels l ON l.family_id = f.id JOIN family_values v ON v.level_id = l.id
		LEFT JOIN family_values pv ON pv.id = v.parent_value_id
		WHERE f.name = $1 GROUP BY l.position, l.name
		UNION ALL
		SELECT 'variant ' || p.name || ' ' || p.selling_price || CASE WHEN p.own_price THEN ' own' ELSE '' END
		FROM products p JOIN product_families f ON f.id = p.family_id WHERE f.name = $1
		ORDER BY 1`, name))
	return out
}

// VAR-21: a products sheet exported from one shop and imported into an empty one
// gives the same family — levels, a parent's own values, variants, an own price.
func TestVAR21_SheetRoundTrip(t *testing.T) {
	t.Parallel()
	a := newShop(t)
	var f famDetail
	a.must(t, a.admin.Do("POST", "/api/v1/admin/families", map[string]any{
		"name": "Phone case", "categoryId": a.cat, "unitId": a.unitPcs, "sellingPrice": "1500", "costPrice": "900",
		"levels": []map[string]any{{"name": "Model", "values": []string{"S21", "iPhone"}},
			{"name": "Colour", "values": []string{"Black", "Blue"}, "own": []map[string]any{{"parent": "iPhone", "values": []string{"Gold"}}}}},
	}, &f))
	a.must(t, sqlxExec(t.Context(), a.db, fmt.Sprintf(`UPDATE products SET selling_price = 1800 WHERE id = %d`, f.variant(t, "Phone case iPhone Gold"))))
	var sheet []byte
	a.must(t, a.admin.Do("GET", "/api/v1/admin/products/export?format=csv", nil, &sheet))

	b := newShop(t)
	r := b.importProducts(t, sheet, false)
	if len(r.Errors) > 0 {
		t.Fatalf("VAR-21: %+v", r.Errors)
	}
	want, got := a.familyShape(t, "Phone case"), b.familyShape(t, "Phone case")
	if fmt.Sprint(want) != fmt.Sprint(got) || len(got) < 5 {
		t.Fatalf("VAR-21: came back as\n%v\nwant\n%v\nnotes %v", got, want, r.Notes)
	}
	b.audit(t)

	// Imported again into the shop that has it: nothing new, no notes about the family.
	r = a.importProducts(t, sheet, true)
	for _, n := range r.Notes {
		if strings.Contains(n, "family") {
			t.Fatalf("VAR-21: a sheet back into its own shop says %q", n)
		}
	}
}

// VAR-22: a full backup restored gives the families back exactly, and the auditor
// passes there.
func TestVAR22_BackupRestore(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	f := s.phoneCase(t)
	s.must(t, sqlxExec(t.Context(), s.db, fmt.Sprintf(`UPDATE products SET selling_price = 1800 WHERE id = %d`, f.variant(t, "Phone case S22 Blue"))))
	cp := ltest.Restored(t, s.db)
	other := &shop{db: cp}
	if want, got := s.familyShape(t, "Phone case"), other.familyShape(t, "Phone case"); fmt.Sprint(want) != fmt.Sprint(got) || len(got) < 4 {
		t.Fatalf("VAR-22: restored as %v, want %v", got, want)
	}
}
