-- +goose Up
CREATE TABLE charging_redemptions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL,
    session_id uuid NOT NULL,
    source_order_id text NOT NULL UNIQUE CHECK (btrim(source_order_id) <> ''),
    energy_wh integer NOT NULL CHECK (energy_wh > 0),
    discount_minutes integer NOT NULL CHECK (discount_minutes > 0),
    recorded_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (lot_id, session_id),
    FOREIGN KEY (lot_id, session_id) REFERENCES parking_sessions (lot_id, id)
);

-- +goose Down
DROP TABLE charging_redemptions;
