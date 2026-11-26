-- +goose Up
CREATE TABLE property_units (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL,
    building_id uuid NOT NULL,
    code text NOT NULL CHECK (length(btrim(code)) BETWEEN 1 AND 64),
    UNIQUE (lot_id, id),
    UNIQUE (lot_id, building_id, code),
    FOREIGN KEY (lot_id, building_id) REFERENCES property_buildings (lot_id, id)
);

-- +goose Down
DROP TABLE property_units;
