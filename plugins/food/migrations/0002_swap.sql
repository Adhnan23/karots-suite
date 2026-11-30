-- +goose Up
-- UPD-6: the previous version (0001) only writes 'apply' / 'dismiss' rows with upto_review set and never
-- touches back_of or to_component_id, so every row it writes passes the widened check, the new shape check and the
-- unique index; Food has also never been released to a shop.
-- FOOD-13: a swap is recorded with the suggestions' changes; it names the ingredient it swapped to.
ALTER TABLE food_recipe_changes ALTER COLUMN upto_review DROP NOT NULL;
ALTER TABLE food_recipe_changes DROP CONSTRAINT food_recipe_changes_kind_check;
ALTER TABLE food_recipe_changes ADD CONSTRAINT food_recipe_changes_kind_check CHECK (kind IN ('apply', 'dismiss', 'swap'));
ALTER TABLE food_recipe_changes ADD COLUMN to_component_id BIGINT REFERENCES products (id);
-- A Swap back names the swap it undid; that swap is then no longer offered.
ALTER TABLE food_recipe_changes ADD COLUMN back_of BIGINT REFERENCES food_recipe_changes (id);
CREATE UNIQUE INDEX food_recipe_changes_back_once ON food_recipe_changes (back_of) WHERE back_of IS NOT NULL;
ALTER TABLE food_recipe_changes ADD CONSTRAINT food_recipe_changes_shape CHECK (
    (kind = 'swap') = (to_component_id IS NOT NULL) AND (kind = 'swap' OR upto_review IS NOT NULL));

-- +goose Down
DELETE FROM food_recipe_changes WHERE kind = 'swap';
ALTER TABLE food_recipe_changes DROP CONSTRAINT food_recipe_changes_shape;
DROP INDEX food_recipe_changes_back_once;
ALTER TABLE food_recipe_changes DROP COLUMN back_of;
ALTER TABLE food_recipe_changes DROP COLUMN to_component_id;
ALTER TABLE food_recipe_changes DROP CONSTRAINT food_recipe_changes_kind_check;
ALTER TABLE food_recipe_changes ADD CONSTRAINT food_recipe_changes_kind_check CHECK (kind IN ('apply', 'dismiss'));
ALTER TABLE food_recipe_changes ALTER COLUMN upto_review SET NOT NULL;
