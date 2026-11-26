-- +goose Up
CREATE TABLE property_vehicles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL,
    occupant_id uuid NOT NULL,
    plate text NOT NULL CHECK (length(btrim(plate)) BETWEEN 1 AND 32),
    UNIQUE (lot_id, id),
    UNIQUE (lot_id, plate),
    FOREIGN KEY (lot_id, occupant_id) REFERENCES property_occupants (lot_id, id)
);

CREATE INDEX property_vehicles_by_occupant ON property_vehicles (lot_id, occupant_id);

-- +goose Down
DROP TABLE property_vehicles;
