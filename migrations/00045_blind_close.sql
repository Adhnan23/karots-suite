-- +goose Up
-- Blind close (DRAW-21–23): a cashier with the tick counts the drawer without
-- being told what should be in it; the shop's switch shows them over / short
-- once their count is saved.
ALTER TABLE users ADD COLUMN blind_close boolean NOT NULL DEFAULT false;
ALTER TABLE settings ADD COLUMN blind_show_difference boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE users DROP COLUMN blind_close;
ALTER TABLE settings DROP COLUMN blind_show_difference;
