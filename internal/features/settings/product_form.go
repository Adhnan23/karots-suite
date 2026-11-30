package settings

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"karots-suite/internal/apperr"

	"github.com/shopspring/decimal"
)

// ProductForm is the shop's shape of the product form (FORM-1): the optional
// fields it hides (core keys and plugin section keys alike, so core never names
// a plugin) and the defaults a new product starts with (FORM-2).
type ProductForm struct {
	Hidden   []string        `json:"hidden"`
	Defaults ProductDefaults `json:"defaults"`
}

// ProductDefaults: a zero value is "no default" (Auto reorder is the default's default).
type ProductDefaults struct {
	TaxRate        string `json:"taxRate"`
	SupplierID     int64  `json:"supplierId"`
	ReorderAuto    *bool  `json:"reorderAuto,omitempty"` // nil = Auto
	ReorderLevel   int    `json:"reorderLevel"`
	TrackSerial    bool   `json:"trackSerial"`
	WarrantyMonths int    `json:"warrantyMonths"`
	NotForSale     bool   `json:"notForSale"`
}

func (f *ProductForm) Scan(src any) error {
	*f = ProductForm{Hidden: []string{}}
	var raw []byte
	switch v := src.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	case nil:
		return nil
	default:
		return fmt.Errorf("product_form: unexpected %T", src)
	}
	if err := json.Unmarshal(raw, f); err != nil {
		// A shape this build can't read: the plain form, never an error on every settings read.
		log.Printf("product_form: ignored, can't read it: %v", err)
		*f = ProductForm{}
	}
	if f.Hidden == nil {
		f.Hidden = []string{}
	}
	return nil
}

func (f ProductForm) Value() (driver.Value, error) { return json.Marshal(f) }

// ValidProductForm checks a form before it's saved: keys short and few, the
// defaults in range (tax 0–100, reorder ≥ 0, warranty 0–600).
func ValidProductForm(f ProductForm) (ProductForm, error) {
	hidden := make([]string, 0, len(f.Hidden))
	seen := map[string]bool{}
	for _, k := range f.Hidden {
		k = strings.TrimSpace(k)
		if k == "" || len(k) > 40 || seen[k] {
			continue
		}
		seen[k] = true
		hidden = append(hidden, k)
	}
	if len(hidden) > 60 {
		return f, apperr.Validation("too many hidden fields")
	}
	f.Hidden = hidden
	d := &f.Defaults
	d.TaxRate = strings.TrimSpace(d.TaxRate)
	if d.TaxRate != "" {
		t, err := decimal.NewFromString(d.TaxRate)
		if err != nil || t.IsNegative() || t.GreaterThan(decimal.NewFromInt(100)) {
			return f, apperr.Validation("the default tax must be 0 to 100")
		}
	}
	if d.ReorderLevel < 0 {
		return f, apperr.Validation("the default reorder level can't be below 0")
	}
	if d.WarrantyMonths < 0 || d.WarrantyMonths > 600 {
		return f, apperr.Validation("the default warranty must be 0 to 600 months")
	}
	return f, nil
}

// ProductForm reads the shop's product form; a default supplier no longer
// active is left out (FORM-2).
func (s *Service) ProductForm(ctx context.Context) (ProductForm, error) {
	var f ProductForm
	if err := s.repo.db.GetContext(ctx, &f, `SELECT product_form FROM settings WHERE id = 1`); err != nil {
		return f, apperr.Internal("failed to load the product form", err)
	}
	if f.Defaults.SupplierID > 0 && !s.activeSupplier(ctx, f.Defaults.SupplierID) {
		f.Defaults.SupplierID = 0
	}
	return f, nil
}

// SetProductForm checks and stores the shop's product form (admin only, at the route).
func (s *Service) SetProductForm(ctx context.Context, in ProductForm) (ProductForm, error) {
	f, err := ValidProductForm(in)
	if err != nil {
		return f, err
	}
	if f.Defaults.SupplierID > 0 && !s.activeSupplier(ctx, f.Defaults.SupplierID) {
		return f, apperr.Validation("that supplier isn't active")
	}
	if _, err := s.repo.db.ExecContext(ctx, `UPDATE settings SET product_form = $1 WHERE id = 1`, f); err != nil {
		return f, apperr.Internal("failed to save the product form", err)
	}
	return f, nil
}

func (s *Service) activeSupplier(ctx context.Context, id int64) bool {
	var ok bool
	_ = s.repo.db.GetContext(ctx, &ok, `SELECT EXISTS (SELECT 1 FROM suppliers WHERE id = $1 AND is_active)`, id)
	return ok
}
