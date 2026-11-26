-- +goose Up
ALTER TABLE parking_lots ADD COLUMN currency text NOT NULL DEFAULT 'CNY' CHECK (currency ~ '^[A-Z]{3}$');

-- +goose Down
ALTER TABLE parking_lots DROP COLUMN currency;
