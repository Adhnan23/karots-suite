package combos

import (
	"context"
	"strconv"

	"karots-suite/internal/plugin"

	"github.com/shopspring/decimal"
)

func key(id int64) string { return "combos-" + strconv.FormatInt(id, 10) }

// setOff is one set's discount at retail, never past its full price (CMB-3; the till's setOff in pricing.ts).
func setOff(typ string, v, full decimal.Decimal) decimal.Decimal {
	var off decimal.Decimal
	switch typ {
	case "percent":
		off = full.Mul(v).Div(hundred).Round(2)
	case "fixed":
		off = v
	default: // price: a set costs v
		off = full.Sub(v)
	}
	return decimal.Min(full, decimal.Max(decimal.Zero, off))
}

// offers: the combos the till can ring now (CMB-11), for customers to see.
func offers(s *Store) func(ctx context.Context) ([]plugin.Offer, error) {
	return func(ctx context.Context) ([]plugin.Offer, error) {
		cs, err := s.Till(ctx)
		if err != nil {
			return nil, err
		}
		out := []plugin.Offer{}
		for _, c := range cs {
			if c.Problems() != "" {
				continue
			}
			save := setOff(c.DiscountType, c.DiscountValue, c.FullPrice)
			o := plugin.Offer{Key: key(c.ID), Kind: "Deal", Title: c.Name, Was: c.FullPrice, Now: c.FullPrice.Sub(save), Save: save}
			if c.EndsOn != nil {
				o.Ends = *c.EndsOn
			}
			for _, it := range c.Items {
				o.Items = append(o.Items, plugin.OfferItem{ProductID: it.ProductID, Name: it.Name, Qty: it.Qty})
			}
			out = append(out, o)
		}
		return out, nil
	}
}
