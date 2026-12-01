package families

import (
	"context"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"karots-suite/internal/apperr"
	appdb "karots-suite/internal/db"
)

// AddLevel adds a level at the end; every variant there is takes value (VAR-10).
func (s *Service) AddLevel(ctx context.Context, id int64, name, value string) error {
	name = strings.TrimSpace(name)
	vals, err := checkValues(name, []string{value})
	if err != nil {
		return err
	}
	if name == "" || len(vals) == 0 {
		return apperr.Validation("name the level and the value the variants have now")
	}
	return appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		if _, err := load(ctx, tx, id); err != nil {
			return err
		}
		var level, val int64
		if err := tx.GetContext(ctx, &level, `
			INSERT INTO family_levels (family_id, position, name)
			SELECT $1, COALESCE(MAX(position), 0) + 1, $2 FROM family_levels WHERE family_id = $1 RETURNING id`, id, name); err != nil {
			return err
		}
		if err := tx.GetContext(ctx, &val, `INSERT INTO family_values (level_id, position, value) VALUES ($1, 1, $2) RETURNING id`,
			level, vals[0]); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO product_variant_values (product_id, level_id, value_id)
			SELECT id, $2, $3 FROM products WHERE family_id = $1`, id, level, val); err != nil {
			return err
		}
		return s.sync(ctx, tx, id)
	})
}

// RemoveLevel drops a level where every parent has a single value (VAR-11); the
// variants lose that value from their names.
func (s *Service) RemoveLevel(ctx context.Context, id, levelID int64) error {
	return appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		f, err := load(ctx, tx, id)
		if err != nil {
			return err
		}
		at := -1
		for i, l := range f.Levels {
			if l.ID == levelID {
				at = i
			}
		}
		if at < 0 {
			return apperr.NotFound("level")
		}
		if len(f.Levels) == 1 {
			return apperr.Validation("a family needs at least one level")
		}
		if len(Expand(f.Levels[:at+1])) != max(len(Expand(f.Levels[:at])), 1) {
			return apperr.Validation(f.Levels[at].Name + " has more than one value somewhere — remove values until one is left first")
		}
		if at+1 < len(f.Levels) {
			if len(f.Levels[at+1].Skips) > 0 {
				return apperr.Validation(f.Levels[at+1].Name + " leaves values out under " + f.Levels[at].Name + " — tick them back first")
			}
			for _, v := range f.Levels[at+1].Values {
				if v.Parent != 0 {
					return apperr.Validation(f.Levels[at+1].Name + " has its own values under " + f.Levels[at].Name + " — make them shared first")
				}
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM product_variant_values WHERE level_id = $1`, levelID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM family_levels WHERE id = $1`, levelID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE family_levels l SET position = n.pos
			FROM (SELECT id, ROW_NUMBER() OVER (ORDER BY position) AS pos FROM family_levels WHERE family_id = $1) n
			WHERE l.id = n.id`, id); err != nil {
			return err
		}
		return s.sync(ctx, tx, id)
	})
}

// ValueEdit is one value in a set: ID 0 = new; a kept ID with new text renames it.
type ValueEdit struct {
	ID    int64
	Text  string
	Price string // its own selling price, "" = none (VAR-5)
	Whole string // its wholesale price
	Cost  string // its cost (pre-fills new variants, VAR-6)
}

// SetValues saves one set of values: a level's shared values (parent nil) or one
// parent's own. New combinations get products (VAR-12), renames rename (VAR-3), a
// removed value's variants are released (VAR-13). An empty own set = that parent
// uses the shared values again.
func (s *Service) SetValues(ctx context.Context, id, levelID int64, parent *int64, edits []ValueEdit) error {
	return appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		f, err := load(ctx, tx, id)
		if err != nil {
			return err
		}
		var lvl *Level
		for i := range f.Levels {
			if f.Levels[i].ID == levelID {
				lvl = &f.Levels[i]
			}
		}
		if lvl == nil {
			return apperr.NotFound("level")
		}
		n := len(edits)
		texts, prices, whole, costs := make([]string, n), make([]string, n), make([]string, n), make([]string, n)
		for i, e := range edits {
			texts[i], prices[i], whole[i], costs[i] = e.Text, e.Price, e.Whole, e.Cost
		}
		clean, priced, err := pricedValues(lvl.Name, texts, prices, whole, costs)
		if err != nil {
			return err
		}
		if len(clean) != len(edits) {
			return apperr.Validation(lvl.Name + ": a value is empty")
		}
		var p int64
		if parent != nil {
			p = *parent
		}
		mine := map[int64]bool{}
		for _, v := range lvl.Values {
			if v.Parent == p {
				mine[v.ID] = true
			}
		}
		kept := map[int64]bool{}
		for _, e := range edits {
			if e.ID != 0 {
				if !mine[e.ID] {
					return apperr.Validation(lvl.Name + ": that value isn't in this set")
				}
				kept[e.ID] = true
			}
		}
		var gone []int64
		for vid := range mine {
			if !kept[vid] {
				gone = append(gone, vid)
			}
		}
		if err := dropValues(ctx, tx, gone); err != nil {
			return err
		}
		// Positions and texts: move every kept value out of the way first, so a
		// swap of two names never trips the one-value-once index mid-way.
		if _, err := tx.ExecContext(ctx, `UPDATE family_values SET value = chr(1) || id WHERE id = ANY($1)`, pq.Array(keys(kept))); err != nil {
			return err
		}
		for i, e := range edits {
			if e.ID != 0 {
				_, err = tx.ExecContext(ctx, `UPDATE family_values SET value = $2, position = $3, selling_price = $4, wholesale_price = $5, cost_price = $6 WHERE id = $1`,
					e.ID, clean[i], i+1, priced.sell[i], priced.whole[i], priced.cost[i])
			} else {
				_, err = tx.ExecContext(ctx, `INSERT INTO family_values (level_id, parent_value_id, position, value, selling_price, wholesale_price, cost_price) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
					levelID, parent, i+1, clean[i], priced.sell[i], priced.whole[i], priced.cost[i])
			}
			if err != nil {
				return err
			}
		}
		return s.sync(ctx, tx, id)
	})
}

// dropValues releases every variant using a removed value or an own value hanging
// under one, then deletes them (own values below go with their parent).
func dropValues(ctx context.Context, tx *sqlx.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	var users []int64
	if err := tx.SelectContext(ctx, &users, `
		WITH RECURSIVE gone AS (
		    SELECT id FROM family_values WHERE id = ANY($1)
		    UNION SELECT v.id FROM family_values v JOIN gone g ON v.parent_value_id = g.id)
		SELECT DISTINCT product_id FROM product_variant_values WHERE value_id IN (SELECT id FROM gone)`, pq.Array(ids)); err != nil {
		return err
	}
	for _, pid := range users {
		if err := release(ctx, tx, pid, false); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM family_values WHERE id = ANY($1)`, pq.Array(ids))
	return err
}

func keys(m map[int64]bool) []int64 {
	out := make([]int64, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// SetSkips says which shared values of a level one parent leaves out (VAR-2): a
// value left out releases its variants there (VAR-13), one ticked back makes them.
func (s *Service) SetSkips(ctx context.Context, id, levelID, parent int64, valueIDs []int64) error {
	return appdb.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		f, err := load(ctx, tx, id)
		if err != nil {
			return err
		}
		at := -1
		for i, l := range f.Levels {
			if l.ID == levelID {
				at = i
			}
		}
		if at < 1 {
			return apperr.Validation("only a level after the first can leave values out")
		}
		okParent, shared := false, map[int64]bool{}
		for _, v := range f.Levels[at-1].Values {
			okParent = okParent || v.ID == parent
		}
		for _, v := range f.Levels[at].Values {
			if v.Parent == 0 {
				shared[v.ID] = true
			}
		}
		if !okParent {
			return apperr.Validation("that isn't a value one level up")
		}
		for _, v := range valueIDs {
			if !shared[v] {
				return apperr.Validation("only a shared value can be left out")
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM family_value_skips WHERE parent_value_id = $1 AND value_id = ANY($2)`,
			parent, pq.Array(keys(shared))); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO family_value_skips (parent_value_id, value_id) SELECT $1, unnest($2::bigint[])`,
			parent, pq.Array(valueIDs)); err != nil {
			return err
		}
		return s.sync(ctx, tx, id)
	})
}
