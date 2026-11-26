-- +goose Up
CREATE TABLE property_buildings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL REFERENCES parking_lots (id),
    code text NOT NULL CHECK (length(btrim(code)) BETWEEN 1 AND 64),
    name text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 120),
    UNIQUE (lot_id, id),
    UNIQUE (lot_id, code)
);

-- +goose Down
DROP TABLE property_buildings;
