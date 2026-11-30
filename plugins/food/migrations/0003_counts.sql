-- +goose Up
-- FOOD-14: the Detailed kitchen switch (recipes, checks, reviews, Swap); off = simple.
ALTER TABLE food_settings ADD COLUMN detailed BOOLEAN NOT NULL DEFAULT false;

-- FOOD-15: what was left in the kitchen at the end of a day, at each item's cost then.
-- Food's own record: core's stock never changes for it.
CREATE TABLE food_counts (
    id  BIGSERIAL PRIMARY KEY,
    day DATE NOT NULL UNIQUE,
    by  BIGINT NOT NULL REFERENCES users (id),
    at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE food_count_lines (
    count_id   BIGINT NOT NULL REFERENCES food_counts (id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products (id),
    qty        NUMERIC(14,6) NOT NULL CHECK (qty >= 0),
    worth      NUMERIC(14,2) NOT NULL CHECK (worth >= 0),
    PRIMARY KEY (count_id, product_id)
);

-- +goose Down
DROP TABLE food_count_lines;
DROP TABLE food_counts;
ALTER TABLE food_settings DROP COLUMN detailed;
