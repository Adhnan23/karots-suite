-- +goose Up
-- SALE-57: a product used in the shop, never offered to sell (a kitchen's flour, carrier bags).
ALTER TABLE products ADD COLUMN not_for_sale boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE products DROP COLUMN not_for_sale;
