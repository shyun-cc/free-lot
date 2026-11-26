-- +goose Up
CREATE TABLE monthly_passes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL REFERENCES parking_lots (id),
    plate text NOT NULL CHECK (btrim(plate) <> ''),
    valid_from timestamptz NOT NULL,
    valid_until timestamptz NOT NULL CHECK (valid_until > valid_from),
    UNIQUE (lot_id, plate, valid_from)
);

-- +goose Down
DROP TABLE monthly_passes;
