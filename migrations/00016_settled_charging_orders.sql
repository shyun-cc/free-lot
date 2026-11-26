-- +goose Up
CREATE TABLE settled_charging_orders (
    source_order_id text PRIMARY KEY CHECK (length(btrim(source_order_id)) BETWEEN 1 AND 128),
    lot_id uuid NOT NULL REFERENCES parking_lots (id),
    plate text NOT NULL CHECK (length(btrim(plate)) BETWEEN 1 AND 32),
    energy_wh integer NOT NULL CHECK (energy_wh > 0),
    started_at timestamptz NOT NULL,
    finished_at timestamptz NOT NULL CHECK (finished_at > started_at),
    UNIQUE (lot_id, source_order_id)
);

CREATE INDEX settled_charging_orders_by_plate ON settled_charging_orders (lot_id, plate, finished_at, started_at);

-- +goose Down
DROP TABLE settled_charging_orders;
