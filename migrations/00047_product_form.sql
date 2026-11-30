-- +goose Up
-- The product form's shape, the shop's own (FORM-1): fields hidden on it and the
-- defaults a new product starts with. '{}' = every field shown, no defaults.
ALTER TABLE settings ADD COLUMN product_form JSONB NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE settings DROP COLUMN product_form;
