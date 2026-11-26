-- +goose Up
CREATE TABLE parking_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL REFERENCES parking_lots (id),
    plate text NOT NULL CHECK (btrim(plate) <> ''),
    entry_lane_id uuid NOT NULL,
    exit_lane_id uuid,
    space_id uuid,
    tariff_version_id uuid NOT NULL,
    entered_at timestamptz NOT NULL,
    exited_at timestamptz CHECK (exited_at >= entered_at),
    CHECK ((exited_at IS NULL) = (exit_lane_id IS NULL)),
    UNIQUE (lot_id, id),
    FOREIGN KEY (lot_id, entry_lane_id) REFERENCES parking_lanes (lot_id, id),
    FOREIGN KEY (lot_id, exit_lane_id) REFERENCES parking_lanes (lot_id, id),
    FOREIGN KEY (lot_id, space_id) REFERENCES parking_spaces (lot_id, id),
    FOREIGN KEY (lot_id, tariff_version_id) REFERENCES tariff_versions (lot_id, id)
);

CREATE UNIQUE INDEX parking_sessions_one_open_per_plate
    ON parking_sessions (lot_id, plate) WHERE exited_at IS NULL;

-- +goose Down
DROP TABLE parking_sessions;
