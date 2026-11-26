-- +goose Up
CREATE TABLE property_occupants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL,
    unit_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('resident', 'merchant')),
    name text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 120),
    UNIQUE (lot_id, id),
    FOREIGN KEY (lot_id, unit_id) REFERENCES property_units (lot_id, id)
);

CREATE INDEX property_occupants_by_unit ON property_occupants (lot_id, unit_id);

-- +goose Down
DROP TABLE property_occupants;
