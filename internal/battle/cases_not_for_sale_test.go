package battle

import (
	"fmt"
	"testing"
)

// SALE-57: a product marked not for sale reaches the till marked, so Sell never
// offers it (search, menu cards, scan); a sale already rung still completes; a
// service is left alone; the stock screens still read it.
func TestSALE57_NotForSale(t *testing.T) {
	t.Parallel()
	s := newShop(t)
	flour := s.stocked(t, "Kitchen flour", s.unitKg, 0, map[string]any{"barcode": "9900000057001"})
	s.addLot(t, flour, "10", "180", "")
	var svc struct{ ID int64 }
	s.must(t, s.admin.Do("POST", "/api/v1/admin/services", map[string]any{"name": "Tea", "categoryId": s.cat, "unitId": 1, "sellingPrice": "80"}, &svc))
	var res struct{ Changed int }
	s.must(t, s.admin.Do("POST", "/api/v1/admin/products/not-for-sale", map[string]any{"productIds": []int64{flour, svc.ID}, "notForSale": true}, &res))
	if res.Changed != 1 {
		t.Errorf("SALE-57: %d changed, want 1 (the service is left alone)", res.Changed)
	}
	type tp struct {
		ID         int64
		NotForSale bool
	}
	var byID, byCode, tea tp
	s.must(t, s.till1.Do("GET", fmt.Sprintf("/api/v1/till/products/%d", flour), nil, &byID))
	s.must(t, s.till1.Do("GET", "/api/v1/till/products/barcode/9900000057001", nil, &byCode))
	s.must(t, s.till1.Do("GET", fmt.Sprintf("/api/v1/till/products/%d", svc.ID), nil, &tea))
	if !byID.NotForSale || !byCode.NotForSale || tea.NotForSale {
		t.Errorf("SALE-57: the till reads flour %v / by scan %v, tea %v", byID.NotForSale, byCode.NotForSale, tea.NotForSale)
	}
	var admin struct{ NotForSale bool }
	s.must(t, s.admin.Do("GET", fmt.Sprintf("/api/v1/admin/products/%d", flour), nil, &admin))
	if !admin.NotForSale {
		t.Error("SALE-57: the admin's product doesn't say not for sale")
	}
	// A cart rung before it was marked still sells: never stop a sale.
	s.must(t, s.till1.Do("POST", "/api/v1/till/drawer/open", map[string]any{"breakdown": map[string]int{"1000": 1}}, nil))
	s.sell(t, s.till1, "0", []line{{"productId": flour, "quantity": "1"}}, cash("500"))
	// Sellable again.
	s.must(t, s.admin.Do("POST", "/api/v1/admin/products/not-for-sale", map[string]any{"productIds": []int64{flour}, "notForSale": false}, nil))
	var again tp // notForSale is left out when false: a fresh value
	s.must(t, s.till1.Do("GET", fmt.Sprintf("/api/v1/till/products/%d", flour), nil, &again))
	if again.NotForSale {
		t.Error("SALE-57: still not for sale after switching it back")
	}
	s.audit(t)
}
