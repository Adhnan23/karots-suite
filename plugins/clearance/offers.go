package clearance

import (
	"context"
	"strconv"

	"karots-suite/internal/plugin"

	"github.com/shopspring/decimal"
)

// Offers: the live markdowns (CLR-1) as customers may see them (CLR-10) — the selling price, the price after
// the markdown and what it saves.
func (s *Store) Offers(ctx context.Context) ([]plugin.Offer, error) {
	var rows []struct {
		ID    int64           `db:"product_id"`
		Name  string          `db:"name"`
		Price decimal.Decimal `db:"selling_price"`
		Type  string          `db:"discount_type"`
		Value decimal.Decimal `db:"discount_value"`
	}
	err := s.db.SelectContext(ctx, &rows, `SELECT m.product_id, p.name, p.selling_price, m.discount_type, m.discount_value
		FROM clearance_markdowns m JOIN products p ON p.id = m.product_id LEFT JOIN stock st ON st.product_id = m.product_id
		WHERE p.is_active AND `+liveSQL+` ORDER BY m.updated_at DESC, m.product_id`)
	if err != nil {
		return nil, err
	}
	out := []plugin.Offer{}
	for _, r := range rows {
		save := r.Value
		if r.Type != "fixed" {
			save = r.Price.Mul(r.Value).Div(decimal.NewFromInt(100)).Round(2)
		}
		save = decimal.Min(r.Price, save)
		out = append(out, plugin.Offer{Key: "clearance-" + strconv.FormatInt(r.ID, 10), Kind: "Clearance", Title: r.Name,
			Items: []plugin.OfferItem{{ProductID: r.ID, Name: r.Name, Qty: decimal.NewFromInt(1)}},
			Was:   r.Price, Now: r.Price.Sub(save), Save: save})
	}
	return out, nil
}
