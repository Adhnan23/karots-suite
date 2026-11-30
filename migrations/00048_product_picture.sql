-- +goose Up
-- A product's picture (PIC-1): only its address in uploads/products ('' = none).
ALTER TABLE products ADD COLUMN picture_url TEXT NOT NULL DEFAULT '';
-- The picture box starts hidden on the product form (Fields to show, PIC-2); a shop switches it on.
UPDATE settings SET product_form = jsonb_set(product_form, '{hidden}',
    COALESCE(product_form -> 'hidden', '[]'::jsonb) || '["picture"]'::jsonb);

-- +goose Down
UPDATE settings SET product_form = jsonb_set(product_form, '{hidden}', (product_form -> 'hidden') - 'picture')
    WHERE product_form ? 'hidden';
ALTER TABLE products DROP COLUMN picture_url;
