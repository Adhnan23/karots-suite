package battle

import (
	"fmt"
	"testing"
)

type productForm struct {
	Hidden   []string `json:"hidden"`
	Defaults struct {
		TaxRate        string `json:"taxRate"`
		SupplierID     int64  `json:"supplierId"`
		ReorderAuto    bool   `json:"reorderAuto"`
		ReorderLevel   int    `json:"reorderLevel"`
		TrackSerial    bool   `json:"trackSerial"`
		WarrantyMonths int    `json:"warrantyMonths"`
		NotForSale     bool   `json:"notForSale"`
	} `json:"defaults"`
}

// FORM-1: the product form's fields and defaults are the shop's: the admin sets
// them, everyone else reads them; nonsense is refused; a gone supplier is left out.
func TestFORM1_ShopWideAdminOnly(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	var sup struct{ ID int64 }
	s.must(t, s.admin.Do("POST", "/api/v1/admin/suppliers", map[string]any{"name": "Form supplier"}, &sup))
	body := map[string]any{"hidden": []string{"wholesale", "some-plugin"},
		"defaults": map[string]any{"taxRate": "18", "supplierId": sup.ID, "reorderAuto": false, "reorderLevel": 5,
			"trackSerial": true, "warrantyMonths": 12, "notForSale": true, "laterKey": 1}}
	s.must(t, s.admin.Do("PUT", "/api/v1/admin/product-form", body, nil))

	var got productForm
	s.must(t, s.admin.Do("GET", "/api/v1/admin/product-form", nil, &got))
	d := got.Defaults
	if len(got.Hidden) != 2 || got.Hidden[1] != "some-plugin" || d.TaxRate != "18" || d.SupplierID != sup.ID ||
		d.ReorderAuto || d.ReorderLevel != 5 || !d.TrackSerial || d.WarrantyMonths != 12 || !d.NotForSale {
		t.Errorf("FORM-1: read back %+v", got)
	}
	if err := s.till1.Do("PUT", "/api/v1/admin/product-form", body, nil); err == nil {
		t.Error("FORM-1: a cashier changed the shop's product form")
	}
	for name, bad := range map[string]map[string]any{
		"tax 101":       {"taxRate": "101"},
		"tax words":     {"taxRate": "abc"},
		"reorder -1":    {"reorderLevel": -1},
		"warranty 601":  {"warrantyMonths": 601},
		"warranty -1":   {"warrantyMonths": -1},
		"no such suppl": {"supplierId": 999999999},
	} {
		if err := s.admin.Do("PUT", "/api/v1/admin/product-form", map[string]any{"hidden": []string{}, "defaults": bad}, nil); err == nil {
			t.Errorf("FORM-1: %s accepted", name)
		}
	}
	// A supplier disabled since is left out of the defaults.
	s.must(t, s.admin.Do("DELETE", fmt.Sprintf("/api/v1/admin/suppliers/%d", sup.ID), nil, nil))
	s.must(t, s.admin.Do("GET", "/api/v1/admin/product-form", nil, &got))
	if got.Defaults.SupplierID != 0 {
		t.Errorf("FORM-2: a disabled supplier is still the default (%d)", got.Defaults.SupplierID)
	}
}

// FORM-2 / SALE-57: a product made with notForSale starts not for sale; a service never does.
func TestFORM2_NotForSaleOnCreate(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	var p struct{ ID int64 }
	s.must(t, s.admin.Do("POST", "/api/v1/admin/products", map[string]any{"name": "Carrier bag", "categoryId": s.cat,
		"unitId": s.unitPcs, "sellingPrice": "5", "notForSale": true}, &p))
	var admin struct{ NotForSale bool }
	s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/products/%d", p.ID), nil, &admin))
	if !admin.NotForSale {
		t.Error("FORM-2: made with notForSale, but it's for sale")
	}
	var plain struct{ ID int64 }
	s.must(t, s.admin.Do("POST", "/api/v1/admin/products", map[string]any{"name": "Plain bag", "categoryId": s.cat,
		"unitId": s.unitPcs, "sellingPrice": "5"}, &plain))
	var pa struct{ NotForSale bool }
	s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/products/%d", plain.ID), nil, &pa))
	if pa.NotForSale {
		t.Error("SALE-57: a plain new product came out not for sale")
	}
	s.audit(t)
}
