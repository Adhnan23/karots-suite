-- +goose Up
-- Variants follow their family (VAR-3/4/5/7), whoever writes the product: the
-- product form, a delivery, Shelf, an import, a category merge, a plugin. Kept in
-- the database so no writer can forget it.
--   * A variant's name is its family's name + its values (VAR-3).
--   * A price / picture written straight onto a variant on the family's makes it
--     its own (VAR-5, 7); otherwise it carries the family's.
--   * A shared field changed on one variant (a category merge, a dated batch
--     marking expiry) changes the family, and so every variant (VAR-4).
--   * A product joining a family takes the family's shared fields.

-- +goose StatementBegin
CREATE FUNCTION family_variant_follow() RETURNS trigger AS $$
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
CREATE TRIGGER products_family_follow
    BEFORE INSERT OR UPDATE ON products
    FOR EACH ROW EXECUTE FUNCTION family_variant_follow();

-- +goose StatementBegin
CREATE FUNCTION family_shared_from_variant() RETURNS trigger AS $$
BEGIN
    IF NEW.family_id IS NULL OR OLD.family_id IS DISTINCT FROM NEW.family_id THEN
        RETURN NULL;
    END IF;
    UPDATE product_families SET
        category_id = NEW.category_id, unit_id = NEW.unit_id, tax_rate = NEW.tax_rate,
        preferred_supplier_id = NEW.preferred_supplier_id, has_expiry = NEW.has_expiry,
        track_serial = NEW.track_serial, warranty_months = NEW.warranty_months
    WHERE id = NEW.family_id
      AND (category_id, unit_id, tax_rate, preferred_supplier_id, has_expiry, track_serial, warranty_months)
          IS DISTINCT FROM
          (NEW.category_id, NEW.unit_id, NEW.tax_rate, NEW.preferred_supplier_id, NEW.has_expiry, NEW.track_serial, NEW.warranty_months);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER products_family_shared
    AFTER UPDATE ON products
    FOR EACH ROW EXECUTE FUNCTION family_shared_from_variant();

-- +goose StatementBegin
CREATE FUNCTION family_to_variants() RETURNS trigger AS $$
BEGIN
    UPDATE products SET
        category_id = NEW.category_id, unit_id = NEW.unit_id, tax_rate = NEW.tax_rate,
        preferred_supplier_id = NEW.preferred_supplier_id, has_expiry = NEW.has_expiry,
        track_serial = NEW.track_serial, warranty_months = NEW.warranty_months
    WHERE family_id = NEW.id;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER product_families_to_variants
    AFTER UPDATE ON product_families
    FOR EACH ROW EXECUTE FUNCTION family_to_variants();

-- A bill line's new selling price for a variant on the family price: "family" =
-- the whole family's (VAR-17); '' = this product's own, as for any product.
ALTER TABLE purchase_items ADD COLUMN price_for VARCHAR(10) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE purchase_items DROP COLUMN price_for;
DROP TRIGGER product_families_to_variants ON product_families;
DROP FUNCTION family_to_variants();
DROP TRIGGER products_family_shared ON products;
DROP FUNCTION family_shared_from_variant();
DROP TRIGGER products_family_follow ON products;
DROP FUNCTION family_variant_follow();
