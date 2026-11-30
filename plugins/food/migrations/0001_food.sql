-- +goose Up
-- Food stage 1: the kitchen review (docs/rules/plugins/food.md).
CREATE TABLE food_settings (
    id                 INTEGER PRIMARY KEY DEFAULT 1,
    tolerance          NUMERIC(5,4) NOT NULL DEFAULT 0.05,
    review_kind        TEXT NOT NULL DEFAULT 'week',
    market_supplier_id BIGINT REFERENCES suppliers (id),
    CONSTRAINT food_settings_singleton CHECK (id = 1),
    CONSTRAINT food_settings_kind CHECK (review_kind IN ('week', 'month')),
    CONSTRAINT food_settings_tolerance CHECK (tolerance > 0 AND tolerance < 1)
);
INSERT INTO food_settings (id) VALUES (1);

-- A closed review: its figures stored so history never shifts (FOOD-5).
CREATE TABLE food_reviews (
    id        BIGSERIAL PRIMARY KEY,
    kind      TEXT NOT NULL CHECK (kind IN ('week', 'month')),
    from_day  DATE NOT NULL,
    to_day    DATE NOT NULL, -- exclusive
    put_out   NUMERIC(14,2) NOT NULL,
    should    NUMERIC(14,2) NOT NULL,
    gap       NUMERIC(14,2) NOT NULL,
    profit    NUMERIC(14,2) NOT NULL,
    left_out  BOOLEAN NOT NULL DEFAULT false,
    note      TEXT NOT NULL DEFAULT '',
    closed_by BIGINT NOT NULL REFERENCES users (id),
    closed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (kind, from_day)
);

CREATE TABLE food_review_lines (
    review_id     BIGINT NOT NULL REFERENCES food_reviews (id) ON DELETE CASCADE,
    product_id    BIGINT NOT NULL REFERENCES products (id),
    put_out_qty   NUMERIC(14,6) NOT NULL,
    put_out_worth NUMERIC(14,2) NOT NULL,
    expected_qty  NUMERIC(14,6) NOT NULL,
    ratio         NUMERIC(10,4),
    PRIMARY KEY (review_id, product_id)
);

-- Each recipe amount's first value, for creep (FOOD-6).
CREATE TABLE food_recipe_first (
    recipe_id    BIGINT NOT NULL REFERENCES products (id),
    component_id BIGINT NOT NULL REFERENCES products (id),
    amount       NUMERIC(14,6) NOT NULL,
    PRIMARY KEY (recipe_id, component_id)
);

-- Every applied or dismissed suggestion: who, when, before → after (FOOD-6).
-- upto_review is the newest review it was made from: only later reviews suggest again.
CREATE TABLE food_recipe_changes (
    id           BIGSERIAL PRIMARY KEY,
    component_id BIGINT NOT NULL REFERENCES products (id),
    kind         TEXT NOT NULL CHECK (kind IN ('apply', 'dismiss')),
    ratio        NUMERIC(10,4) NOT NULL,
    upto_review  BIGINT NOT NULL REFERENCES food_reviews (id),
    by           BIGINT NOT NULL REFERENCES users (id),
    at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    before       JSONB NOT NULL DEFAULT '{}',
    after        JSONB NOT NULL DEFAULT '{}'
);

-- +goose Down
DROP TABLE food_recipe_changes;
DROP TABLE food_recipe_first;
DROP TABLE food_review_lines;
DROP TABLE food_reviews;
DROP TABLE food_settings;
