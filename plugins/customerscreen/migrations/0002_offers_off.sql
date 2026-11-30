-- +goose Up
-- The offer sources (plugins' keys) the admin switched off on the screen (CSC-15); none = every offer shows.
ALTER TABLE cs_settings ADD COLUMN offers_off TEXT[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE cs_settings DROP COLUMN offers_off;
