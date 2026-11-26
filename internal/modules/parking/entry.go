package parking

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/shyun-cc/free-lot/internal/dbutil"
)

type Entry struct {
	EventID    string    `json:"eventId"`
	LaneID     string    `json:"laneId"`
	Plate      string    `json:"plate"`
	OccurredAt time.Time `json:"occurredAt"`
}

type Session struct {
	ID               string     `json:"id"`
	LotID            string     `json:"lotId"`
	Plate            string     `json:"plate"`
	EntryLaneID      string     `json:"entryLaneId"`
	ExitLaneID       *string    `json:"exitLaneId,omitempty"`
	SpaceID          *string    `json:"spaceId,omitempty"`
	TariffVersionID  string     `json:"tariffVersionId"`
	EnteredAt        time.Time  `json:"enteredAt"`
	ExitedAt         *time.Time `json:"exitedAt,omitempty"`
	MonthlyPassValid *bool      `json:"monthlyPassValid,omitempty"`
}

const sessionColumns = `s.id, s.lot_id, s.plate, s.entry_lane_id, s.exit_lane_id,
	s.space_id, s.tariff_version_id, s.entered_at, s.exited_at, s.monthly_pass_valid`

func scanSession(row interface{ Scan(...any) error }) (Session, error) {
	var s Session
	err := row.Scan(&s.ID, &s.LotID, &s.Plate, &s.EntryLaneID, &s.ExitLaneID, &s.SpaceID, &s.TariffVersionID,
		&s.EnteredAt, &s.ExitedAt, &s.MonthlyPassValid)
	return s, err
}

func (s *Store) GetSession(ctx context.Context, lot, id string) (Session, error) {
	return scanSession(s.db.QueryRowContext(ctx, `SELECT `+sessionColumns+` FROM parking_sessions s
		WHERE s.lot_id = $1 AND s.id = $2`, lot, id))
}

func checkLane(ctx context.Context, tx *sql.Tx, lot, lane, direction string) error {
	var actual string
	err := tx.QueryRowContext(ctx, "SELECT direction FROM parking_lanes WHERE lot_id = $1 AND id = $2", lot, lane).Scan(&actual)
	if err != nil {
		return err
	}
	if actual != direction && actual != "bidirectional" {
		return dbutil.ErrConflict
	}
	return nil
}

func (s *Store) Enter(ctx context.Context, lot string, input Entry) (Session, error) {
	input.EventID, input.Plate = strings.TrimSpace(input.EventID), dbutil.Plate(input.Plate)
	input.OccurredAt = dbutil.Timestamp(input.OccurredAt)
	if !dbutil.ValidID(input.LaneID) || !dbutil.Text(input.EventID, 128) || !dbutil.Text(input.Plate, 32) ||
		input.OccurredAt.IsZero() || input.OccurredAt.After(dbutil.Timestamp(time.Now())) {
		return Session{}, dbutil.ErrInvalid
	}
	return dbutil.LotTransaction(ctx, s.db, lot, func(tx *sql.Tx) (Session, error) {
		existing, err := scanSession(tx.QueryRowContext(ctx, `SELECT `+sessionColumns+`
			FROM gate_entry_events e JOIN parking_sessions s ON s.lot_id = e.lot_id AND s.id = e.session_id
			WHERE e.lot_id = $1 AND e.lane_id = $2 AND e.event_id = $3`, lot, input.LaneID, input.EventID))
		if err == nil {
			if existing.Plate != input.Plate || !existing.EnteredAt.Equal(input.OccurredAt) {
				return Session{}, dbutil.ErrConflict
			}
			return existing, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Session{}, err
		}
		if err := checkLane(ctx, tx, lot, input.LaneID, "entry"); err != nil {
			return Session{}, err
		}
		var overlaps bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM parking_sessions
			WHERE lot_id = $1 AND plate = $2 AND (exited_at IS NULL OR exited_at > $3))`,
			lot, input.Plate, input.OccurredAt).Scan(&overlaps)
		if err != nil {
			return Session{}, err
		}
		if overlaps {
			return Session{}, dbutil.ErrConflict
		}
		var tariff string
		err = tx.QueryRowContext(ctx, `SELECT id FROM tariff_versions WHERE lot_id = $1
			AND effective_from <= $2 ORDER BY effective_from DESC LIMIT 1`, lot, input.OccurredAt).Scan(&tariff)
		if errors.Is(err, sql.ErrNoRows) {
			return Session{}, dbutil.ErrConflict
		}
		if err != nil {
			return Session{}, err
		}
		session, err := scanSession(tx.QueryRowContext(ctx, `
			INSERT INTO parking_sessions AS s (lot_id, plate, entry_lane_id, tariff_version_id, entered_at, monthly_pass_valid, space_id)
			VALUES ($1, $2, $3, $4, $5,
				EXISTS (SELECT 1 FROM monthly_passes WHERE lot_id = $1 AND plate = $2 AND valid_from <= $5 AND valid_until > $5),
				(SELECT b.space_id FROM property_space_bindings b JOIN property_vehicles v
				ON v.lot_id = b.lot_id AND v.id = b.vehicle_id
				WHERE b.lot_id = $1 AND v.plate = $2 AND b.valid_from <= $5 AND b.valid_until > $5))
			RETURNING `+sessionColumns, lot, input.Plate, input.LaneID, tariff, input.OccurredAt))
		if err != nil {
			return Session{}, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO gate_entry_events (lot_id, lane_id, event_id, session_id)
			VALUES ($1, $2, $3, $4)`, lot, input.LaneID, input.EventID, session.ID)
		return session, err
	})
}
