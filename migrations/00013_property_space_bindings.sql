-- +goose Up
CREATE TABLE property_space_bindings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL,
    vehicle_id uuid NOT NULL,
    space_id uuid NOT NULL,
    valid_from timestamptz NOT NULL,
    valid_until timestamptz NOT NULL CHECK (valid_until > valid_from),
    UNIQUE (lot_id, vehicle_id, valid_from),
    FOREIGN KEY (lot_id, vehicle_id) REFERENCES property_vehicles (lot_id, id),
    FOREIGN KEY (lot_id, space_id) REFERENCES parking_spaces (lot_id, id)
);

CREATE INDEX property_space_bindings_by_space ON property_space_bindings (lot_id, space_id, valid_from);

-- +goose Down
DROP TABLE property_space_bindings;
