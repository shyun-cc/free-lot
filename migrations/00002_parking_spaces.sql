-- +goose Up
CREATE TABLE parking_spaces (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL REFERENCES parking_lots (id),
    code text NOT NULL CHECK (btrim(code) <> ''),
    UNIQUE (lot_id, id),
    UNIQUE (lot_id, code)
);

-- +goose Down
DROP TABLE parking_spaces;
