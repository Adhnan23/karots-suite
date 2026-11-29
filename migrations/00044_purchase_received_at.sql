-- +goose Up
-- When a bill's goods came in (PUR-15); NULL while it is still an order. Bills
-- from before keep their own day (the order's, for one received later).
ALTER TABLE purchases ADD COLUMN received_at timestamptz;
UPDATE purchases SET received_at = created_at WHERE status <> 'draft';
CREATE INDEX idx_purchases_received_at ON purchases (received_at);

-- +goose Down
ALTER TABLE purchases DROP COLUMN received_at;
