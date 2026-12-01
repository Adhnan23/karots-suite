-- +goose Up
-- A parent leaves out some shared values (VAR-2, user 2026-12-01): its own values
-- now ADD to the shared ones, and these rows say which shared ones it doesn't have.
CREATE TABLE family_value_skips (
    parent_value_id BIGINT NOT NULL REFERENCES family_values(id) ON DELETE CASCADE,
    value_id        BIGINT NOT NULL REFERENCES family_values(id) ON DELETE CASCADE,
    PRIMARY KEY (parent_value_id, value_id)
);
-- Families made before this kept a parent with own values to only those: they keep
-- exactly what they have — every shared value at that level is left out for it.
INSERT INTO family_value_skips (parent_value_id, value_id)
SELECT DISTINCT o.parent_value_id, s.id
FROM family_values o JOIN family_values s ON s.level_id = o.level_id AND s.parent_value_id IS NULL
WHERE o.parent_value_id IS NOT NULL;

-- +goose Down
DROP TABLE family_value_skips;
