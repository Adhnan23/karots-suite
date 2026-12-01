package pocketcashier

import (
	"context"

	"karots-suite/internal/features/families"
)

// The families a phone's Sell screen folds and picks from offline (PKT-17). Only
// their shape: stock and prices are the copy's products. JSON as core's FamilyLevel.
type phoneFamily struct {
	ID       int64          `json:"id"`
	Name     string         `json:"name"`
	Barcode  string         `json:"barcode"`
	Levels   []phoneLevel   `json:"levels"`
	Variants []phoneVariant `json:"variants"`
}

type phoneLevel struct {
	ID       int64        `json:"id"`
	Name     string       `json:"name"`
	Position int          `json:"position"`
	Values   []phoneValue `json:"values"`
	Skips    []phoneSkip  `json:"skips"`
}

type phoneValue struct {
	ID       int64  `json:"id"`
	ParentID int64  `json:"parentId"`
	Text     string `json:"text"`
}

type phoneSkip struct {
	ParentID int64 `json:"parentId"`
	ValueID  int64 `json:"valueId"`
}

type phoneVariant struct {
	ProductID int64   `json:"productId"`
	ValueIDs  []int64 `json:"valueIds"`
}

// familiesPart reads every family (core, read-only) for the phones' parts.
func (p *Plugin) familiesPart(ctx context.Context) (any, error) {
	svc := families.NewService(p.core.DB)
	list, err := svc.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]phoneFamily, 0, len(list))
	for _, s := range list {
		f, err := svc.Get(ctx, s.ID)
		if err != nil {
			return nil, err
		}
		pf := phoneFamily{ID: f.ID, Name: f.Name, Levels: []phoneLevel{}, Variants: []phoneVariant{}}
		if f.Barcode != nil {
			pf.Barcode = *f.Barcode
		}
		for _, l := range f.Levels {
			pl := phoneLevel{ID: l.ID, Name: l.Name, Position: l.Position, Values: []phoneValue{}, Skips: []phoneSkip{}}
			for _, v := range l.Values {
				pl.Values = append(pl.Values, phoneValue{ID: v.ID, ParentID: v.Parent, Text: v.Text})
			}
			for _, k := range l.Skips {
				pl.Skips = append(pl.Skips, phoneSkip{ParentID: k.Parent, ValueID: k.Value})
			}
			pf.Levels = append(pf.Levels, pl)
		}
		for _, v := range f.Variants {
			if v.Active {
				pf.Variants = append(pf.Variants, phoneVariant{ProductID: v.ProductID, ValueIDs: v.ValueIDs})
			}
		}
		out = append(out, pf)
	}
	return out, nil
}
