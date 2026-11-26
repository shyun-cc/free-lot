-- +goose Up
CREATE TABLE parking_exit_quotes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    lot_id uuid NOT NULL,
    session_id uuid NOT NULL,
    lane_id uuid NOT NULL,
    quoted_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL CHECK (expires_at > quoted_at),
    currency text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    gross_minor bigint NOT NULL CHECK (gross_minor >= 0),
    due_minor bigint NOT NULL CHECK (due_minor BETWEEN 0 AND gross_minor),
    received_minor bigint CHECK (received_minor = due_minor),
    confirmed_at timestamptz,
    charging_order_id text,
    charging_minutes integer NOT NULL CHECK (charging_minutes >= 0),
    CHECK ((confirmed_at IS NULL) = (received_minor IS NULL)),
    CHECK ((charging_order_id IS NULL) = (charging_minutes = 0)),
    FOREIGN KEY (lot_id, session_id) REFERENCES parking_sessions (lot_id, id),
    FOREIGN KEY (lot_id, lane_id) REFERENCES parking_lanes (lot_id, id),
    FOREIGN KEY (lot_id, charging_order_id) REFERENCES settled_charging_orders (lot_id, source_order_id)
);

CREATE UNIQUE INDEX parking_exit_quotes_one_confirmation ON parking_exit_quotes (lot_id, session_id) WHERE confirmed_at IS NOT NULL;
CREATE INDEX parking_exit_quotes_by_confirmation ON parking_exit_quotes (lot_id, confirmed_at) WHERE confirmed_at IS NOT NULL;

-- +goose Down
DROP TABLE parking_exit_quotes;
