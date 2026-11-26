-- +goose Up
CREATE TABLE charging_policies (
    lot_id uuid PRIMARY KEY REFERENCES parking_lots (id),
    enabled boolean NOT NULL DEFAULT false,
    minimum_wh integer NOT NULL CHECK (minimum_wh > 0),
    discount_minutes integer NOT NULL CHECK (discount_minutes > 0)
);

-- +goose Down
DROP TABLE charging_policies;
