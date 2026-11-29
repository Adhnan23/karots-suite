-- +goose Up
-- A customer is overdue when their oldest unpaid debt is older than this many
-- days (CUST-19): the shop's number (0 = never), unless the customer has their
-- own (NULL = follow the shop).
ALTER TABLE settings ADD COLUMN customer_overdue_days integer NOT NULL DEFAULT 30;
ALTER TABLE customers ADD COLUMN overdue_days integer;

-- +goose Down
ALTER TABLE settings DROP COLUMN customer_overdue_days;
ALTER TABLE customers DROP COLUMN overdue_days;
