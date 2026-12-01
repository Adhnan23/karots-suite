// Package families groups products into families (docs/rules/variants.md): one
// item in many sizes / colours / models, each variant still a real product. The
// database keeps every variant following its family (migration 00050); this
// package owns the levels and values and makes or releases the variant products.
package families

import (
	"sort"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// Level is one way the item differs (Model, Colour …), in Position order.
type Level struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Position int     `json:"position"`
	Values   []Value `json:"values"`
}

// Value is one choice at a level. Parent 0 = shared by every parent; otherwise it
// is one of that parent value's own values (VAR-2).
type Value struct {
	ID       int64            `json:"id"`
	Parent   int64            `json:"parent"`
	Text     string           `json:"text"`
	Position int              `json:"position"`
	Price    *decimal.Decimal `json:"price" db:"selling_price"` // its own selling price (VAR-5), nil = none
	Whole    *decimal.Decimal `json:"whole" db:"wholesale_price"`
	Cost     *decimal.Decimal `json:"cost" db:"cost_price"` // pre-fills new variants (VAR-6)
}

// Combo is one value per level, in level order: one variant.
type Combo []Value

// Key names a combination by its value ids.
func (c Combo) Key() string {
	var b strings.Builder
	for i, v := range c {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatInt(v.ID, 10))
	}
	return b.String()
}

// Choices is what a parent picks from at a level: its own values when it has
// any, else the level's shared values (VAR-2), in position order.
func Choices(l Level, parent int64) []Value {
	var own, shared []Value
	for _, v := range l.Values {
		switch {
		case v.Parent == 0:
			shared = append(shared, v)
		case parent != 0 && v.Parent == parent:
			own = append(own, v)
		}
	}
	out := shared
	if len(own) > 0 {
		out = own
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Position < out[j].Position })
	return out
}

// Expand lists every combination of the levels (VAR-1), in picking order.
func Expand(levels []Level) []Combo {
	if len(levels) == 0 {
		return nil
	}
	out := []Combo{{}}
	for _, l := range levels {
		var next []Combo
		for _, c := range out {
			var parent int64
			if len(c) > 0 {
				parent = c[len(c)-1].ID
			}
			for _, v := range Choices(l, parent) {
				n := make(Combo, len(c), len(c)+1)
				copy(n, c)
				next = append(next, append(n, v))
			}
		}
		out = next
	}
	return out
}

// VariantName is the family's name and the values in level order (VAR-3).
func VariantName(family string, c Combo) string {
	parts := []string{family}
	for _, v := range c {
		parts = append(parts, v.Text)
	}
	return strings.Join(parts, " ")
}

// sameText: values compare ignoring case and outer spaces (VAR-1).
func sameText(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
