-- +goose Up
-- A product's picture (PIC-1): only its address in uploads/products ('' = none).
ALTER TABLE products ADD COLUMN picture_url TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE products DROP COLUMN picture_url;
