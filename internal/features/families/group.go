package families

import (
	"context"
	"errors"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"

	"karots-suite/internal/apperr"
	appdb "karots-suite/internal/db"
)

// Member is an existing product joining the new family, with its value at each level.
type Member struct {
	ProductID int64
	Values    []string
}

// GroupInput is Make a family (VAR-14): the family's fields, its level names, and
// the products with their values. Levels are worked out from the members.
type GroupInput struct {
	Input
	LevelNames []string
	Members    []Member
}

// Preview says what Make a family will do before it does it.
type Preview struct {
	Members []MemberChange `json:"members"`
	Refused []Refused      `json:"refused"`
	New     []string       `json:"new"` // variants it will make (combinations no member has)
}

type MemberChange struct {
	ProductID int64    `json:"productId"`
	Name      string   `json:"name"`
	NewName   string   `json:"newName"`
	OwnPrice  bool     `json:"ownPrice"`
	Changes   []string `json:"changes"` // shared fields taking the family's: category, tax, supplier, warranty, picture
}

type Refused struct {
	ProductID int64  `json:"productId"`
	Name      string `json:"name"`
	Why       string `json:"why"`
}

var errPreview = errors.New("preview only")

// GroupPreview runs Make a family and rolls it back: the preview is exactly what
// the save would do.
func (s *Service) GroupPreview(ctx context.Context, in GroupInput) (*Preview, error) {
	var p *Preview
	err := appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		var err error
		if _, p, err = s.group(ctx, tx, in); err != nil {
			return err
		}
		return errPreview
	})
	if errors.Is(err, errPreview) {
		err = nil
	}
	return p, err
}

// Group makes the family from the members, all in one save or none (VAR-14).
func (s *Service) Group(ctx context.Context, in GroupInput) (int64, error) {
	var id int64
	err := appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		var err error
		var p *Preview
		if id, p, err = s.group(ctx, tx, in); err != nil {
			return err
		}
		if len(p.Refused) > 0 {
			return apperr.Validation(p.Refused[0].Name + ": " + p.Refused[0].Why)
		}
		return nil
	})
	return id, err
}

type memberRow struct {
	ID          int64           `db:"id"`
	Name        string          `db:"name"`
	UnitID      int64           `db:"unit_id"`
	CategoryID  int64           `db:"category_id"`
	TaxRate     decimal.Decimal `db:"tax_rate"`
	SupplierID  *int64          `db:"preferred_supplier_id"`
	Warranty    int             `db:"warranty_months"`
	Picture     string          `db:"picture_url"`
	HasExpiry   bool            `db:"has_expiry"`
	TrackSerial bool            `db:"track_serial"`
	Service     bool            `db:"is_service"`
	Merged      bool            `db:"merged"`
	InFamily    bool            `db:"in_family"`
	History     bool            `db:"history"`
	Selling     decimal.Decimal `db:"selling_price"`
	Wholesale   decimal.Decimal `db:"wholesale_price"`
}

func (s *Service) group(ctx context.Context, tx *sqlx.Tx, in GroupInput) (int64, *Preview, error) {
	r, err := in.check()
	if err != nil {
		return 0, nil, err
	}
	levels := len(in.LevelNames)
	if levels == 0 || len(in.Members) == 0 {
		return 0, nil, apperr.Validation("name the levels and pick the products")
	}
	ids := make([]int64, len(in.Members))
	seen := map[string]bool{}
	for i, m := range in.Members {
		ids[i] = m.ProductID
		vals, err := checkValues("values", m.Values)
		if err != nil || len(vals) != levels || len(m.Values) != levels {
			return 0, nil, apperr.Validation("give every product one value per level")
		}
		in.Members[i].Values = vals
		k := strings.ToLower(strings.Join(vals, "\x00"))
		if seen[k] {
			return 0, nil, apperr.Validation(strings.Join(vals, " ") + " is given to two products")
		}
		seen[k] = true
	}
	var rows []memberRow
	if err := tx.SelectContext(ctx, &rows, `
		SELECT p.id, p.name, p.unit_id, p.category_id, p.tax_rate, p.preferred_supplier_id, p.warranty_months,
		       p.picture_url, p.has_expiry, p.track_serial, p.is_service, p.merged_into_id IS NOT NULL AS merged,
		       p.family_id IS NOT NULL AS in_family, p.selling_price, p.wholesale_price,
		       EXISTS (SELECT 1 FROM stock_movements WHERE product_id = p.id) OR EXISTS (SELECT 1 FROM sale_items WHERE product_id = p.id)
		         OR EXISTS (SELECT 1 FROM purchase_items WHERE product_id = p.id) AS history
		FROM products p WHERE p.id = ANY($1)`, pq.Array(ids)); err != nil {
		return 0, nil, err
	}
	byID := map[int64]memberRow{}
	for _, m := range rows {
		byID[m.ID] = m
	}
	p := &Preview{Members: []MemberChange{}, Refused: []Refused{}, New: []string{}}
	for _, mem := range in.Members {
		m, ok := byID[mem.ProductID]
		why := ""
		switch {
		case !ok || m.Merged:
			why = "it no longer exists"
		case m.InFamily:
			why = "it is already in a family"
		case m.Service:
			why = "a service can't be a variant"
		case m.History && m.UnitID != in.UnitID:
			why = "it is counted in another unit"
		case m.History && m.HasExpiry != in.HasExpiry:
			why = "its expiry setting differs from the family's"
		case m.History && m.TrackSerial != in.TrackSerial:
			why = "its serial-number setting differs from the family's"
		}
		if why != "" {
			p.Refused = append(p.Refused, Refused{ProductID: mem.ProductID, Name: m.Name, Why: why})
		}
	}
	if len(p.Refused) > 0 {
		return 0, p, nil
	}
	in.Levels = levelsFrom(in.LevelNames, in.Members)
	id, err := insertFamily(ctx, tx, r, in.Input)
	if err != nil {
		return 0, nil, err
	}
	f, err := load(ctx, tx, id)
	if err != nil {
		return 0, nil, err
	}
	for _, mem := range in.Members {
		m := byID[mem.ProductID]
		combo := comboOf(f.Levels, mem.Values)
		if len(combo) != levels {
			return 0, nil, apperr.Validation(m.Name + ": its values don't fit the levels")
		}
		for i, v := range combo {
			if _, err := tx.ExecContext(ctx, `INSERT INTO product_variant_values (product_id, level_id, value_id) VALUES ($1, $2, $3)`,
				m.ID, f.Levels[i].ID, v.ID); err != nil {
				return 0, nil, err
			}
		}
		own := !m.Selling.Equal(r.selling) || !m.Wholesale.Equal(r.whole)
		if _, err := tx.ExecContext(ctx, `UPDATE products SET family_id = $2, own_price = $3 WHERE id = $1`, m.ID, id, own); err != nil {
			return 0, nil, err
		}
		p.Members = append(p.Members, MemberChange{ProductID: m.ID, Name: m.Name, NewName: VariantName(r.name, combo),
			OwnPrice: own, Changes: changes(m, in.Input, r)})
	}
	if err := s.sync(ctx, tx, id); err != nil {
		return 0, nil, err
	}
	if err := tx.SelectContext(ctx, &p.New, `SELECT name FROM products WHERE family_id = $1 AND NOT (id = ANY($2)) ORDER BY id`,
		id, pq.Array(ids)); err != nil {
		return 0, nil, err
	}
	return id, p, nil
}

// levelsFrom works out the levels from the members: a level's values are shared
// when every parent (by its text one level up) uses the same set; otherwise the
// commonest set is shared and the others are those parents' own (VAR-2).
func levelsFrom(names []string, members []Member) []LevelInput {
	out := make([]LevelInput, len(names))
	for i, name := range names {
		out[i].Name = strings.TrimSpace(name)
		if i == 0 {
			for _, m := range members {
				out[i].Values = addOnce(out[i].Values, m.Values[0])
			}
			continue
		}
		var parents []string
		sets := map[string][]string{}
		for _, m := range members {
			pk := strings.ToLower(m.Values[i-1])
			if _, ok := sets[pk]; !ok {
				parents = append(parents, m.Values[i-1])
			}
			sets[pk] = addOnce(sets[pk], m.Values[i])
		}
		count := map[string]int{}
		best, bestN := "", 0
		for _, pr := range parents {
			k := strings.ToLower(strings.Join(sets[strings.ToLower(pr)], "\x00"))
			count[k]++
			if count[k] > bestN {
				best, bestN = k, count[k]
			}
		}
		for _, pr := range parents {
			if set := sets[strings.ToLower(pr)]; strings.ToLower(strings.Join(set, "\x00")) == best && out[i].Values == nil {
				out[i].Values = set
			}
		}
		// Every other parent: the shared ones it lacks are left out, the rest are its extras (VAR-2).
		for _, pr := range parents {
			set := sets[strings.ToLower(pr)]
			if strings.ToLower(strings.Join(set, "\x00")) == best {
				continue
			}
			o := OwnInput{Parent: pr}
			for _, v := range out[i].Values {
				if !hasText(set, v) {
					o.Skip = append(o.Skip, v)
				}
			}
			for _, v := range set {
				if !hasText(out[i].Values, v) {
					o.Values = append(o.Values, v)
				}
			}
			out[i].Own = append(out[i].Own, o)
		}
	}
	return out
}

func addOnce(list []string, v string) []string {
	for _, o := range list {
		if sameText(o, v) {
			return list
		}
	}
	return append(list, v)
}

// comboOf walks the levels picking the member's values by text.
func comboOf(levels []Level, vals []string) Combo {
	var c Combo
	var parent int64
	for i, l := range levels {
		for _, v := range Choices(l, parent) {
			if sameText(v.Text, vals[i]) {
				c = append(c, v)
				parent = v.ID
				break
			}
		}
	}
	return c
}

func changes(m memberRow, in Input, r row) []string {
	var out []string
	if m.CategoryID != in.CategoryID {
		out = append(out, "category")
	}
	if !m.TaxRate.Equal(r.tax) {
		out = append(out, "tax")
	}
	if (m.SupplierID == nil) != (in.SupplierID == nil) || (m.SupplierID != nil && *m.SupplierID != *in.SupplierID) {
		out = append(out, "supplier")
	}
	if m.Warranty != in.WarrantyMonths {
		out = append(out, "warranty")
	}
	if m.Picture != in.Picture {
		out = append(out, "picture")
	}
	return out
}

func hasText(list []string, v string) bool {
	for _, o := range list {
		if sameText(o, v) {
			return true
		}
	}
	return false
}
