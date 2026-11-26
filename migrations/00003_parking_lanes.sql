-- +goose Up
CREATE TABLE parking_lanes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL REFERENCES parking_lots (id),
    code text NOT NULL CHECK (btrim(code) <> ''),
    direction text NOT NULL CHECK (direction IN ('entry', 'exit', 'bidirectional')),
    UNIQUE (lot_id, id),
    UNIQUE (lot_id, code)
);

-- +goose Down
DROP TABLE parking_lanes;
