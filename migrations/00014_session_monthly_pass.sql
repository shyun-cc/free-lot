-- +goose Up
ALTER TABLE parking_sessions ADD COLUMN monthly_pass_valid boolean;
CREATE INDEX parking_sessions_by_plate_time ON parking_sessions (lot_id, plate, entered_at);
CREATE INDEX parking_sessions_by_entry_time ON parking_sessions (lot_id, entered_at);
CREATE INDEX parking_sessions_by_exit_time ON parking_sessions (lot_id, exited_at) WHERE exited_at IS NOT NULL;

-- +goose Down
DROP INDEX parking_sessions_by_exit_time;
DROP INDEX parking_sessions_by_entry_time;
DROP INDEX parking_sessions_by_plate_time;
ALTER TABLE parking_sessions DROP COLUMN monthly_pass_valid;
