package charging

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/shyun-cc/free-lot/internal/dbutil"
)

type Store struct{ DB *sql.DB }

func (s Store) Policy(ctx context.Context, lot string) (Policy, error) {
	var value Policy
	err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(p.enabled, false), COALESCE(p.minimum_wh, 0),
		COALESCE(p.discount_minutes, 0) FROM parking_lots lots
		LEFT JOIN charging_policies p ON p.lot_id = lots.id WHERE lots.id = $1`, lot).
		Scan(&value.Enabled, &value.MinimumWh, &value.DiscountMinutes)
	return value, err
}

func (s Store) SavePolicy(ctx context.Context, lot string, value Policy) (Policy, error) {
	if value.MinimumWh <= 0 || value.DiscountMinutes <= 0 {
		return Policy{}, dbutil.ErrInvalid
	}
	return dbutil.LotTransaction(ctx, s.DB, lot, func(tx *sql.Tx) (Policy, error) {
		_, err := tx.ExecContext(ctx, `INSERT INTO charging_policies (lot_id, enabled, minimum_wh, discount_minutes)
			VALUES ($1, $2, $3, $4) ON CONFLICT (lot_id) DO UPDATE SET
			enabled = EXCLUDED.enabled, minimum_wh = EXCLUDED.minimum_wh, discount_minutes = EXCLUDED.discount_minutes`,
			lot, value.Enabled, value.MinimumWh, value.DiscountMinutes)
		return value, err
	})
}

type OrderInput struct {
	ID         string    `json:"sourceOrderId"`
	Plate      string    `json:"plate"`
	EnergyWh   int32     `json:"energyWh"`
	StartedAt  time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt"`
}

func (s Store) Record(ctx context.Context, lot string, input OrderInput) (SettledOrder, error) {
	input.ID, input.Plate = strings.TrimSpace(input.ID), dbutil.Plate(input.Plate)
	if !dbutil.Text(input.ID, 128) || !dbutil.Text(input.Plate, 32) || input.EnergyWh <= 0 ||
		!dbutil.ValidPeriod(input.StartedAt, input.FinishedAt) || dbutil.Timestamp(input.FinishedAt).After(dbutil.Timestamp(time.Now())) {
		return SettledOrder{}, dbutil.ErrInvalid
	}
	input.StartedAt, input.FinishedAt = dbutil.Timestamp(input.StartedAt), dbutil.Timestamp(input.FinishedAt)
	return dbutil.LotTransaction(ctx, s.DB, lot, func(tx *sql.Tx) (SettledOrder, error) {
		_, err := tx.ExecContext(ctx, `INSERT INTO settled_charging_orders (lot_id, source_order_id, plate, energy_wh, started_at, finished_at)
			VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (source_order_id) DO NOTHING`,
			lot, input.ID, input.Plate, input.EnergyWh, input.StartedAt, input.FinishedAt)
		if err != nil {
			return SettledOrder{}, err
		}
		order := SettledOrder{LotID: lot, ID: input.ID}
		err = tx.QueryRowContext(ctx, `SELECT plate, energy_wh, started_at, finished_at FROM settled_charging_orders
			WHERE lot_id = $1 AND source_order_id = $2`, lot, input.ID).
			Scan(&order.Plate, &order.EnergyWh, &order.StartedAt, &order.FinishedAt)
		if errors.Is(err, sql.ErrNoRows) {
			return SettledOrder{}, dbutil.ErrConflict
		}
		if err != nil {
			return SettledOrder{}, err
		}
		if order.Plate != input.Plate || order.EnergyWh != input.EnergyWh ||
			!order.StartedAt.Equal(input.StartedAt) || !order.FinishedAt.Equal(input.FinishedAt) {
			return SettledOrder{}, dbutil.ErrConflict
		}
		return order, nil
	})
}

type Redemption struct {
	OrderID  string
	EnergyWh int32
	Minutes  int32
}

// Candidate runs under the lot transaction. The current session is evaluated
// through the quote time and every other session through its recorded exit.
func Candidate(ctx context.Context, tx *sql.Tx, sessionID string, session Session) (Redemption, error) {
	var policy Policy
	err := tx.QueryRowContext(ctx, `SELECT enabled, minimum_wh, discount_minutes FROM charging_policies
		WHERE lot_id = $1`, session.LotID).Scan(&policy.Enabled, &policy.MinimumWh, &policy.DiscountMinutes)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !policy.Enabled) {
		return Redemption{}, nil
	}
	if err != nil {
		return Redemption{}, err
	}
	order := SettledOrder{LotID: session.LotID, Plate: session.Plate}
	err = tx.QueryRowContext(ctx, `
		SELECT o.source_order_id, o.energy_wh, o.started_at, o.finished_at
		FROM settled_charging_orders o
		WHERE o.lot_id = $1 AND o.plate = $2 AND o.energy_wh >= $3
		  AND o.finished_at > $4 AND o.started_at < $5 AND o.finished_at <= $5
		  AND NOT EXISTS (SELECT 1 FROM charging_redemptions r
			  WHERE r.lot_id = o.lot_id AND (r.source_order_id = o.source_order_id OR r.session_id = $6))
		  AND NOT EXISTS (SELECT 1 FROM parking_sessions s
			  WHERE s.lot_id = o.lot_id AND s.plate = o.plate AND s.id <> $6
			    AND s.entered_at < o.finished_at AND COALESCE(s.exited_at, $5) > o.started_at
			    AND COALESCE(s.exited_at, $5) > s.entered_at)
		ORDER BY o.finished_at, o.source_order_id LIMIT 1`,
		session.LotID, session.Plate, policy.MinimumWh, session.EnteredAt, session.ExitedAt, sessionID).
		Scan(&order.ID, &order.EnergyWh, &order.StartedAt, &order.FinishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Redemption{}, nil
	}
	if err != nil {
		return Redemption{}, err
	}
	minutes := Discount(policy, session, order)
	if minutes == 0 {
		return Redemption{}, nil
	}
	return Redemption{order.ID, order.EnergyWh, minutes}, nil
}

func Redeem(ctx context.Context, tx *sql.Tx, lot, session string, value Redemption) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO charging_redemptions (lot_id, session_id, source_order_id, settled_order_id, energy_wh, discount_minutes)
		VALUES ($1, $2, $3, $3, $4, $5)`, lot, session, value.OrderID, value.EnergyWh, value.Minutes)
	return err
}
