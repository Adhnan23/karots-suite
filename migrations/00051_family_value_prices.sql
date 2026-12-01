-- +goose Up
-- A value may carry a selling price (VAR-5, user 2026-12-01): size L = 180 for every
-- colour. A variant not on its own price takes the price of its last priced value,
-- else the family's. NULL = the value sets no price.
ALTER TABLE family_values ADD COLUMN selling_price NUMERIC(12,2);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION family_variant_follow() RETURNS trigger AS $$
DECLARE
    f    product_families%ROWTYPE;
    vals TEXT;
    vp   NUMERIC(12,2);
    price NUMERIC(12,2);
    own_change BOOLEAN := TG_OP = 'UPDATE' AND OLD.family_id IS NOT DISTINCT FROM NEW.family_id;
BEGIN
    IF NEW.family_id IS NULL THEN
        RETURN NEW;
    END IF;
    SELECT * INTO f FROM product_families WHERE id = NEW.family_id;
    SELECT fv.selling_price INTO vp
    FROM product_variant_values v
    JOIN family_levels l ON l.id = v.level_id
    JOIN family_values fv ON fv.id = v.value_id
    WHERE v.product_id = NEW.id AND fv.selling_price IS NOT NULL
    ORDER BY l.position DESC LIMIT 1;
    price := COALESCE(vp, f.selling_price);
    IF own_change AND NOT NEW.own_price
       AND (NEW.selling_price, NEW.wholesale_price) IS DISTINCT FROM (OLD.selling_price, OLD.wholesale_price)
       AND (NEW.selling_price, NEW.wholesale_price) IS DISTINCT FROM (price, f.wholesale_price) THEN
        NEW.own_price := true;
    END IF;
    IF own_change AND NOT NEW.own_picture
       AND NEW.picture_url IS DISTINCT FROM OLD.picture_url AND NEW.picture_url IS DISTINCT FROM f.picture_url THEN
        NEW.own_picture := true;
    END IF;
    IF NOT NEW.own_price THEN
        NEW.selling_price := price;
        NEW.wholesale_price := f.wholesale_price;
    END IF;
    IF NOT NEW.own_picture THEN
        NEW.picture_url := f.picture_url;
    END IF;
    IF NOT own_change THEN
        NEW.category_id := f.category_id;
        NEW.unit_id := f.unit_id;
        NEW.tax_rate := f.tax_rate;
        NEW.preferred_supplier_id := f.preferred_supplier_id;
        NEW.has_expiry := f.has_expiry;
        NEW.track_serial := f.track_serial;
        NEW.warranty_months := f.warranty_months;
    END IF;
    SELECT string_agg(fv.value, ' ' ORDER BY l.position) INTO vals
    FROM product_variant_values v
    JOIN family_levels l ON l.id = v.level_id
    JOIN family_values fv ON fv.id = v.value_id
    WHERE v.product_id = NEW.id;
    IF vals IS NOT NULL THEN
        NEW.name := f.name || ' ' || vals;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION family_variant_follow() RETURNS trigger AS $$
DECLARE
    f    product_families%ROWTYPE;
    vals TEXT;
    own_change BOOLEAN := TG_OP = 'UPDATE' AND OLD.family_id IS NOT DISTINCT FROM NEW.family_id;
BEGIN
    IF NEW.family_id IS NULL THEN
        RETURN NEW;
    END IF;
    SELECT * INTO f FROM product_families WHERE id = NEW.family_id;
    IF own_change AND NOT NEW.own_price
       AND (NEW.selling_price, NEW.wholesale_price) IS DISTINCT FROM (OLD.selling_price, OLD.wholesale_price)
       AND (NEW.selling_price, NEW.wholesale_price) IS DISTINCT FROM (f.selling_price, f.wholesale_price) THEN
        NEW.own_price := true;
    END IF;
    IF own_change AND NOT NEW.own_picture
       AND NEW.picture_url IS DISTINCT FROM OLD.picture_url AND NEW.picture_url IS DISTINCT FROM f.picture_url THEN
        NEW.own_picture := true;
    END IF;
    IF NOT NEW.own_price THEN
        NEW.selling_price := f.selling_price;
        NEW.wholesale_price := f.wholesale_price;
    END IF;
    IF NOT NEW.own_picture THEN
        NEW.picture_url := f.picture_url;
    END IF;
    IF NOT own_change THEN
        NEW.category_id := f.category_id;
        NEW.unit_id := f.unit_id;
        NEW.tax_rate := f.tax_rate;
        NEW.preferred_supplier_id := f.preferred_supplier_id;
        NEW.has_expiry := f.has_expiry;
        NEW.track_serial := f.track_serial;
        NEW.warranty_months := f.warranty_months;
    END IF;
    SELECT string_agg(fv.value, ' ' ORDER BY l.position) INTO vals
    FROM product_variant_values v
    JOIN family_levels l ON l.id = v.level_id
    JOIN family_values fv ON fv.id = v.value_id
    WHERE v.product_id = NEW.id;
    IF vals IS NOT NULL THEN
        NEW.name := f.name || ' ' || vals;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
ALTER TABLE family_values DROP COLUMN selling_price;
