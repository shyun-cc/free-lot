package parking

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/shyun-cc/free-lot/internal/dbutil"
)

const WebPageSize = 50

func (s *Store) ActiveSessions(ctx context.Context, lot, plate string, offset int) ([]Session, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+sessionColumns+` FROM parking_sessions s
		WHERE s.lot_id = $1 AND s.exited_at IS NULL AND ($2 = '' OR s.plate = $2)
		ORDER BY s.entered_at DESC, s.id DESC LIMIT $3 OFFSET $4`, lot, plate, WebPageSize+1, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Session{}
	for rows.Next() {
		session, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, session)
	}
	return result, rows.Err()
}

type GateEvent struct {
	SessionID  string    `json:"sessionId"`
	EventID    string    `json:"eventId,omitempty"`
	LaneCode   string    `json:"laneCode"`
	Plate      string    `json:"plate"`
	Direction  string    `json:"direction"`
	OccurredAt time.Time `json:"occurredAt"`
}

func (s *Store) GateEvents(ctx context.Context, lot, plate string, offset int) ([]GateEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT events.id, events.plate, events.direction, events.occurred_at, events.event_id, lanes.code FROM (
			SELECT s.id, s.lot_id, s.entry_lane_id AS lane, s.plate, 'entry' AS direction,
				s.entered_at AS occurred_at, COALESCE(e.event_id, '') AS event_id
			FROM parking_sessions s
			LEFT JOIN gate_entry_events e ON e.lot_id = s.lot_id AND e.session_id = s.id
			WHERE s.lot_id = $1 AND ($2 = '' OR s.plate = $2)
			UNION ALL
			SELECT s.id, s.lot_id, s.exit_lane_id, s.plate, 'exit', s.exited_at, ''
			FROM parking_sessions s
			WHERE s.lot_id = $1 AND s.exited_at IS NOT NULL AND ($2 = '' OR s.plate = $2)
		) events JOIN parking_lanes lanes ON lanes.lot_id = events.lot_id AND lanes.id = events.lane
		ORDER BY events.occurred_at DESC, events.id DESC, events.direction
		LIMIT $3 OFFSET $4`, lot, plate, WebPageSize+1, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []GateEvent{}
	for rows.Next() {
		var event GateEvent
		if err := rows.Scan(&event.SessionID, &event.Plate, &event.Direction,
			&event.OccurredAt, &event.EventID, &event.LaneCode); err != nil {
			return nil, err
		}
		result = append(result, event)
	}
	return result, rows.Err()
}

type OwnerBill struct {
	SessionID       string    `json:"sessionId"`
	EnteredAt       time.Time `json:"enteredAt"`
	QuotedAt        time.Time `json:"quotedAt"`
	ExpiresAt       time.Time `json:"expiresAt"`
	Currency        string    `json:"currency"`
	GrossMinor      int64     `json:"grossMinor"`
	DueMinor        int64     `json:"dueMinor"`
	ChargingMinutes int32     `json:"chargingMinutes"`
	ChargingWh      int32     `json:"chargingWh"`
}

func (s *Store) PreviewBill(ctx context.Context, lot, plate string, at time.Time, chargingEnabled bool) (*OwnerBill, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var bill OwnerBill
	err = tx.QueryRowContext(ctx, `SELECT id, entered_at FROM parking_sessions
		WHERE lot_id = $1 AND plate = $2 AND exited_at IS NULL`, lot, plate).Scan(&bill.SessionID, &bill.EnteredAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if at.IsZero() {
		at = time.Now()
	}
	bill.QuotedAt = dbutil.Timestamp(at)
	if bill.QuotedAt.Before(bill.EnteredAt) {
		return nil, dbutil.ErrConflict
	}
	bill.ExpiresAt = bill.QuotedAt.Add(quoteLifetime)
	gross, due, currency, redemption, err := priceExit(ctx, tx, lot, bill.SessionID, bill.QuotedAt, chargingEnabled)
	if err != nil {
		return nil, err
	}
	bill.GrossMinor, bill.DueMinor, bill.Currency = gross, due, currency
	bill.ChargingMinutes, bill.ChargingWh = redemption.Minutes, redemption.EnergyWh
	return &bill, tx.Commit()
}

func (s *Store) OwnerPasses(ctx context.Context, lot, plate string) ([]PassInput, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT plate, valid_from, valid_until FROM monthly_passes
		WHERE lot_id = $1 AND plate = $2 ORDER BY valid_from DESC, valid_until DESC`, lot, plate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []PassInput{}
	for rows.Next() {
		var pass PassInput
		if err := rows.Scan(&pass.Plate, &pass.ValidFrom, &pass.ValidUntil); err != nil {
			return nil, err
		}
		result = append(result, pass)
	}
	return result, rows.Err()
}
