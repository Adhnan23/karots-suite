package families

import (
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"karots-suite/internal/apperr"
	"karots-suite/internal/money"
)

// MaxVariants keeps one save from making thousands of products by a slip of the
// grid (a 4th level of 10 sizes on 60 colour-models).
const MaxVariants = 500

type Service struct{ db *sqlx.DB }

func NewService(db *sqlx.DB) *Service { return &Service{db: db} }

// Family is the family with its levels and variants (Get).
type Family struct {
	ID             int64           `db:"id"`
	Name           string          `db:"name"`
	CategoryID     int64           `db:"category_id"`
	UnitID         int64           `db:"unit_id"`
	TaxRate        decimal.Decimal `db:"tax_rate"`
	SupplierID     *int64          `db:"preferred_supplier_id"`
	HasExpiry      bool            `db:"has_expiry"`
	TrackSerial    bool            `db:"track_serial"`
	WarrantyMonths int             `db:"warranty_months"`
	Picture        string          `db:"picture_url"`
	Selling        decimal.Decimal `db:"selling_price"`
	Wholesale      decimal.Decimal `db:"wholesale_price"`
	Cost           decimal.Decimal `db:"cost_price"`
	Barcode        *string         `db:"barcode"`
	Levels         []Level         `db:"-"`
	Variants       []Variant       `db:"-"`
}

// Variant is one product of the family.
type Variant struct {
	ProductID  int64           `db:"id"`
	Name       string          `db:"name"`
	Barcode    *string         `db:"barcode"`
	Selling    decimal.Decimal `db:"selling_price"`
	Wholesale  decimal.Decimal `db:"wholesale_price"`
	Cost       decimal.Decimal `db:"cost_price"`
	OwnPrice   bool            `db:"own_price"`
	OwnPicture bool            `db:"own_picture"`
	Picture    string          `db:"picture_url"`
	Active     bool            `db:"is_active"`
	Stock      decimal.Decimal `db:"stock"`
	ValueIDs   []int64         `db:"-"` // in level order
	Values     []string        `db:"-"`
}

// Input is the family's own fields: what every variant shares (VAR-4) and the
// family prices (VAR-5/6). Levels are read only by Create (later changes go
// through AddLevel / RemoveLevel / SetValues).
type Input struct {
	Name           string
	CategoryID     int64
	UnitID         int64
	TaxRate        string
	SupplierID     *int64
	HasExpiry      bool
	TrackSerial    bool
	WarrantyMonths int
	Picture        string
	Selling        string
	Wholesale      string
	Cost           string
	Barcode        string // "" = none
	RepriceStock   bool   // Update: lots on the shelf follow the new family price too
	Levels         []LevelInput
}

// LevelInput: a level's shared values, and the parents (by their value's text one
// level up) that have their own instead.
type LevelInput struct {
	Name   string
	Values []string
	Prices []string // a value's own selling price, by position ("" = none, VAR-5)
	Whole  []string // its wholesale price (VAR-5)
	Costs  []string // its cost: pre-fills new variants (VAR-6)
	Own    []OwnInput
}

type OwnInput struct {
	Parent string
	Skip   []string // shared values this parent leaves out (by text, VAR-2)
	Values []string // its extra values
	Prices []string
	Whole  []string
	Costs  []string
}

type row struct {
	name                      string
	tax, selling, whole, cost decimal.Decimal
	barcode                   *string
}

func (in Input) check() (row, error) {
	var r row
	r.name = strings.Join(strings.Fields(in.Name), " ")
	if r.name == "" {
		return r, apperr.Validation("a family needs a name")
	}
	if in.CategoryID <= 0 || in.UnitID <= 0 {
		return r, apperr.Validation("choose a category and a unit")
	}
	if in.WarrantyMonths < 0 || in.WarrantyMonths > 600 {
		return r, apperr.Validation("warranty must be 0 to 600 months")
	}
	var err error
	for _, f := range []struct {
		s   string
		d   *decimal.Decimal
		say string
	}{{in.TaxRate, &r.tax, "tax"}, {in.Selling, &r.selling, "selling price"}, {in.Wholesale, &r.whole, "wholesale price"}, {in.Cost, &r.cost, "cost"}} {
		if strings.TrimSpace(f.s) == "" {
			continue
		}
		if *f.d, err = money.Parse(f.s); err != nil || f.d.IsNegative() {
			return r, apperr.Validation("the " + f.say + " isn't a number")
		}
	}
	if b := strings.TrimSpace(in.Barcode); b != "" {
		r.barcode = &b
	}
	return r, nil
}

// checkValues: a set has at least one value and none twice (VAR-1).
func checkValues(level string, vals []string) ([]string, error) {
	var out []string
	for _, v := range vals {
		v = strings.Join(strings.Fields(v), " ")
		if v == "" {
			continue
		}
		for _, o := range out {
			if sameText(o, v) {
				return nil, apperr.Validation(level + ": " + v + " is there twice")
			}
		}
		if len(v) > 60 {
			return nil, apperr.Validation(level + ": " + v + " is too long")
		}
		out = append(out, v)
	}
	return out, nil
}

func dupBarcode(err error) error {
	if err != nil && strings.Contains(err.Error(), "barcode") && strings.Contains(err.Error(), "already used") {
		return apperr.Conflict("that barcode is already on another product or family")
	}
	return err
}

// valuePrices is one set's prices by position: selling, wholesale, cost (nil = none).
type valuePrices struct{ sell, whole, cost []*decimal.Decimal }

// pricedValues checks a set (VAR-1) and reads its prices ("" or missing = none).
func pricedValues(level string, vals []string, cols ...[]string) ([]string, valuePrices, error) {
	var keep []string
	var at []int
	for i, v := range vals {
		if strings.TrimSpace(v) != "" {
			keep, at = append(keep, v), append(at, i)
		}
	}
	clean, err := checkValues(level, keep)
	if err != nil {
		return nil, valuePrices{}, err
	}
	var out [3][]*decimal.Decimal
	for c := range out {
		out[c] = make([]*decimal.Decimal, len(clean))
		if c >= len(cols) {
			continue
		}
		for k, i := range at {
			if i >= len(cols[c]) || strings.TrimSpace(cols[c][i]) == "" {
				continue
			}
			d, err := money.Parse(strings.TrimSpace(cols[c][i]))
			if err != nil || d.IsNegative() {
				return nil, valuePrices{}, apperr.Validation(level + ": " + clean[k] + "'s price isn't a number")
			}
			out[c][k] = &d
		}
	}
	return clean, valuePrices{out[0], out[1], out[2]}, nil
}
