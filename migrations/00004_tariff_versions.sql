-- +goose Up
CREATE TABLE tariff_versions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL REFERENCES parking_lots (id),
    effective_from timestamptz NOT NULL,
    free_minutes integer NOT NULL CHECK (free_minutes >= 0),
    step_minutes integer NOT NULL CHECK (step_minutes > 0),
    step_price_minor integer NOT NULL CHECK (step_price_minor >= 0),
    UNIQUE (lot_id, id),
    UNIQUE (lot_id, effective_from)
);

-- +goose Down
DROP TABLE tariff_versions;
