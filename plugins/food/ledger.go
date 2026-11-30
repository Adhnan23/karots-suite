package food

import "karots-suite/internal/ledgercheck"

// Food's rules the data can show (docs/rules/plugins/food.md). A closed review
// is never compared with a fresh recompute: FOOD-5 says later changes must not
// move it. Its own figures must agree with each other.
func init() {
	// FOOD-4: gap = put out − should.
	ledgercheck.Add("FOOD-4", `
		SELECT 'food review ' || id, format('put out %s − should %s ≠ gap %s', put_out, should, gap)
		FROM food_reviews WHERE gap <> put_out - should`)
	// FOOD-2: put out = Σ its ingredients' put out worth.
	ledgercheck.Add("FOOD-2", `
		SELECT 'food review ' || r.id, format('put out %s, its lines %s', r.put_out, COALESCE(l.worth, 0))
		FROM food_reviews r LEFT JOIN (SELECT review_id, SUM(put_out_worth) AS worth FROM food_review_lines GROUP BY review_id) l
		  ON l.review_id = r.id
		WHERE r.put_out <> COALESCE(l.worth, 0)`)
	// FOOD-6: a ratio only when both quantities are above zero, and it is their quotient.
	ledgercheck.Add("FOOD-6", `
		SELECT 'food review ' || review_id || ' product ' || product_id, format('%s ÷ %s, ratio %s', put_out_qty, expected_qty, ratio)
		FROM food_review_lines
		WHERE (ratio IS NULL) <> (put_out_qty <= 0 OR expected_qty <= 0)
		   OR (ratio IS NOT NULL AND ratio <> ROUND(put_out_qty / expected_qty, 4))`)
	// FOOD-5: a left-out review says why.
	ledgercheck.Add("FOOD-5", `
		SELECT 'food review ' || id, 'left out with no note' FROM food_reviews WHERE left_out AND note = ''`)
	// FOOD-5: a review is a Monday week or a calendar month.
	ledgercheck.Add("FOOD-5", `
		SELECT 'food review ' || id, format('%s %s → %s', kind, from_day, to_day) FROM food_reviews
		WHERE (kind = 'week' AND (EXTRACT(ISODOW FROM from_day) <> 1 OR to_day <> from_day + 7))
		   OR (kind = 'month' AND (EXTRACT(DAY FROM from_day) <> 1 OR to_day <> (from_day + INTERVAL '1 month')::date))`)
	// FOOD-11: no Food row names a product merged away.
	ledgercheck.Add("FOOD-11", `
		SELECT 'food ' || x.t || ' ' || x.id, 'names product ' || x.pid || ', merged into ' || p.merged_into_id
		FROM (SELECT 'review line' AS t, review_id || '/' || product_id AS id, product_id AS pid FROM food_review_lines
		      UNION ALL SELECT 'first value', recipe_id || '/' || component_id, recipe_id FROM food_recipe_first
		      UNION ALL SELECT 'first value', recipe_id || '/' || component_id, component_id FROM food_recipe_first
		      UNION ALL SELECT 'recipe change', id::text, component_id FROM food_recipe_changes
		      UNION ALL SELECT 'recipe change', id::text, to_component_id FROM food_recipe_changes WHERE to_component_id IS NOT NULL
		      UNION ALL SELECT 'count line', count_id || '/' || product_id, product_id FROM food_count_lines) x
		JOIN products p ON p.id = x.pid WHERE p.merged_into_id IS NOT NULL`)
}
