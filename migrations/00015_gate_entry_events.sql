-- +goose Up
CREATE TABLE gate_entry_events (
    lot_id uuid NOT NULL,
    lane_id uuid NOT NULL,
    event_id text NOT NULL CHECK (length(btrim(event_id)) BETWEEN 1 AND 128),
    session_id uuid NOT NULL,
    PRIMARY KEY (lot_id, lane_id, event_id),
    UNIQUE (lot_id, session_id),
    FOREIGN KEY (lot_id, lane_id) REFERENCES parking_lanes (lot_id, id),
    FOREIGN KEY (lot_id, session_id) REFERENCES parking_sessions (lot_id, id)
);

-- +goose Down
DROP TABLE gate_entry_events;
