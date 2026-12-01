package battle

import (
	"fmt"
	"testing"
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
