package food

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// mergeProduct moves Food's rows off a merged-away product (core ProductMerger,
// FOOD-11). Each DELETE removes what the UPDATE after it would double, the way
// core merges product_recipes.
func mergeProduct(ctx context.Context, tx *sqlx.Tx, from, into int64) error {
	for _, q := range []string{
		// A closed review holding both: one line, quantities added, ratio again (totals unchanged).
		`UPDATE food_review_lines k SET put_out_qty = k.put_out_qty + d.put_out_qty,
		        put_out_worth = k.put_out_worth + d.put_out_worth, expected_qty = k.expected_qty + d.expected_qty,
		        ratio = CASE WHEN k.put_out_qty + d.put_out_qty > 0 AND k.expected_qty + d.expected_qty > 0
		                     THEN ROUND((k.put_out_qty + d.put_out_qty) / (k.expected_qty + d.expected_qty), 4) END
		   FROM food_review_lines d WHERE d.product_id = $1 AND k.product_id = $2 AND k.review_id = d.review_id`,
		`DELETE FROM food_review_lines d USING food_review_lines k
		  WHERE d.product_id = $1 AND k.product_id = $2 AND k.review_id = d.review_id`,
		`UPDATE food_review_lines SET product_id = $2 WHERE product_id = $1`,
		// First values: a line naming the other product would become itself; the kept one's wins.
		`DELETE FROM food_recipe_first WHERE (recipe_id = $1 AND component_id = $2) OR (recipe_id = $2 AND component_id = $1)`,
		`DELETE FROM food_recipe_first d USING food_recipe_first k
		  WHERE d.recipe_id = $1 AND k.recipe_id = $2 AND k.component_id = d.component_id`,
		`UPDATE food_recipe_first SET recipe_id = $2 WHERE recipe_id = $1`,
		`DELETE FROM food_recipe_first d USING food_recipe_first k
		  WHERE d.component_id = $1 AND k.component_id = $2 AND k.recipe_id = d.recipe_id`,
		`UPDATE food_recipe_first SET component_id = $2 WHERE component_id = $1`,
		// A count holding both: one line, quantities and worth added.
		`UPDATE food_count_lines k SET qty = k.qty + d.qty, worth = k.worth + d.worth
		   FROM food_count_lines d WHERE d.product_id = $1 AND k.product_id = $2 AND k.count_id = d.count_id`,
		`DELETE FROM food_count_lines d USING food_count_lines k
		  WHERE d.product_id = $1 AND k.product_id = $2 AND k.count_id = d.count_id`,
		`UPDATE food_count_lines SET product_id = $2 WHERE product_id = $1`,
		// The suggestion history follows the ingredient.
		`UPDATE food_recipe_changes SET component_id = $2 WHERE component_id = $1`,
		`UPDATE food_recipe_changes SET to_component_id = $2 WHERE to_component_id = $1`,
	} {
		if _, err := tx.ExecContext(ctx, q, from, into); err != nil {
			return err
		}
	}
	return nil
}
