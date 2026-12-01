-- +goose Up
-- Product families (VAR): one item in many sizes / colours / models. Each variant
-- stays a real product; the family holds what they share and the products copy it
-- (VAR-4), so nothing that reads products changes.
CREATE TABLE product_families (
    id                    BIGSERIAL PRIMARY KEY,
    name                  VARCHAR(150) NOT NULL,
    category_id           BIGINT NOT NULL REFERENCES categories(id),
    unit_id               BIGINT NOT NULL REFERENCES units(id),
    tax_rate              NUMERIC(5,2) NOT NULL DEFAULT 0,
    preferred_supplier_id BIGINT REFERENCES suppliers(id),
    has_expiry            BOOLEAN NOT NULL DEFAULT false,
    track_serial          BOOLEAN NOT NULL DEFAULT false,
    warranty_months       INTEGER NOT NULL DEFAULT 0,
    picture_url           TEXT NOT NULL DEFAULT '',
    -- The family price (VAR-5) and the cost that only pre-fills (VAR-6).
    selling_price         NUMERIC(12,2) NOT NULL DEFAULT 0,
    wholesale_price       NUMERIC(12,2) NOT NULL DEFAULT 0,
    cost_price            NUMERIC(12,4) NOT NULL DEFAULT 0,
    -- A maker's one code for every variant (VAR-9); NULL = none.
    barcode               VARCHAR(50) UNIQUE,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Levels in order (Model, Colour, Size …), any number.
CREATE TABLE family_levels (
    id        BIGSERIAL PRIMARY KEY,
    family_id BIGINT NOT NULL REFERENCES product_families(id) ON DELETE CASCADE,
    position  INTEGER NOT NULL,
    name      VARCHAR(60) NOT NULL,
    UNIQUE (family_id, position) DEFERRABLE INITIALLY DEFERRED
);

-- A level's values: parent_value_id NULL = shared by every parent; set = that
-- parent's own values (a parent with any own values uses only those, VAR-2).
CREATE TABLE family_values (
    id              BIGSERIAL PRIMARY KEY,
    level_id        BIGINT NOT NULL REFERENCES family_levels(id) ON DELETE CASCADE,
    parent_value_id BIGINT REFERENCES family_values(id) ON DELETE CASCADE,
    position        INTEGER NOT NULL,
    value           VARCHAR(60) NOT NULL
);
-- UPD-6: the unique index is on a table this migration makes; the version before never touches it.
CREATE UNIQUE INDEX family_values_once
    ON family_values (level_id, COALESCE(parent_value_id, 0), lower(btrim(value)));

-- A variant's value at each level of its family.
CREATE TABLE product_variant_values (
    product_id BIGINT NOT NULL REFERENCES products(id),
    level_id   BIGINT NOT NULL REFERENCES family_levels(id) ON DELETE CASCADE,
    value_id   BIGINT NOT NULL REFERENCES family_values(id),
    PRIMARY KEY (product_id, level_id)
);

ALTER TABLE products
    ADD COLUMN family_id   BIGINT REFERENCES product_families(id),
    ADD COLUMN own_price   BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN own_picture BOOLEAN NOT NULL DEFAULT false;
CREATE INDEX idx_products_family ON products (family_id) WHERE family_id IS NOT NULL;

-- One code, one owner (VAR-9): a family's barcode is checked against products and
-- extras, and theirs against families, under the same per-code lock.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION barcode_one_product() RETURNS trigger AS $$
BEGIN
    IF NEW.barcode IS NULL THEN
        RETURN NEW;
    END IF;
    PERFORM pg_advisory_xact_lock(hashtext('barcode:' || NEW.barcode));
    IF TG_TABLE_NAME = 'product_families' THEN
        IF EXISTS (SELECT 1 FROM products WHERE barcode = NEW.barcode)
           OR EXISTS (SELECT 1 FROM product_barcodes WHERE barcode = NEW.barcode) THEN
            RAISE EXCEPTION 'barcode % is already used', NEW.barcode USING ERRCODE = 'unique_violation';
        END IF;
        RETURN NEW;
    END IF;
    IF EXISTS (SELECT 1 FROM product_families WHERE barcode = NEW.barcode) THEN
        RAISE EXCEPTION 'barcode % is already used', NEW.barcode USING ERRCODE = 'unique_violation';
    END IF;
    IF TG_TABLE_NAME = 'products' THEN
        DELETE FROM product_barcodes WHERE barcode = NEW.barcode AND product_id = NEW.id AND pack_id IS NULL;
        IF EXISTS (SELECT 1 FROM product_barcodes WHERE barcode = NEW.barcode) THEN
            RAISE EXCEPTION 'barcode % is already used', NEW.barcode USING ERRCODE = 'unique_violation';
        END IF;
    ELSIF EXISTS (SELECT 1 FROM products WHERE barcode = NEW.barcode) THEN
        RAISE EXCEPTION 'barcode % is already used', NEW.barcode USING ERRCODE = 'unique_violation';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER product_families_barcode_one_owner
    BEFORE INSERT OR UPDATE OF barcode ON product_families
    FOR EACH ROW EXECUTE FUNCTION barcode_one_product();

-- +goose Down
DROP TRIGGER product_families_barcode_one_owner ON product_families;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION barcode_one_product() RETURNS trigger AS $$
BEGIN
    IF NEW.barcode IS NULL THEN
        RETURN NEW;
    END IF;
    PERFORM pg_advisory_xact_lock(hashtext('barcode:' || NEW.barcode));
    IF TG_TABLE_NAME = 'products' THEN
        DELETE FROM product_barcodes WHERE barcode = NEW.barcode AND product_id = NEW.id AND pack_id IS NULL;
        IF EXISTS (SELECT 1 FROM product_barcodes WHERE barcode = NEW.barcode) THEN
            RAISE EXCEPTION 'barcode % is already used', NEW.barcode USING ERRCODE = 'unique_violation';
        END IF;
    ELSIF EXISTS (SELECT 1 FROM products WHERE barcode = NEW.barcode) THEN
        RAISE EXCEPTION 'barcode % is already used', NEW.barcode USING ERRCODE = 'unique_violation';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
DROP INDEX idx_products_family;
ALTER TABLE products DROP COLUMN own_picture, DROP COLUMN own_price, DROP COLUMN family_id;
DROP TABLE product_variant_values;
DROP TABLE family_values;
DROP TABLE family_levels;
DROP TABLE product_families;
