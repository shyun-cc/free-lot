package parking

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/shyun-cc/free-lot/internal/dbutil"
	"github.com/shyun-cc/free-lot/internal/modules/billing"
	"github.com/shyun-cc/free-lot/internal/modules/charging"
)

const quoteLifetime = 5 * time.Minute

type ExitRequest struct {
	SessionID string `json:"sessionId"`
	Plate     string `json:"plate"`
	LaneID    string `json:"laneId"`
}

type ExitQuote struct {
	ID              string     `json:"id"`
	LotID           string     `json:"lotId"`
	SessionID       string     `json:"sessionId"`
	LaneID          string     `json:"laneId"`
	QuotedAt        time.Time  `json:"quotedAt"`
	ExpiresAt       time.Time  `json:"expiresAt"`
	Currency        string     `json:"currency"`
	GrossMinor      int64      `json:"grossMinor"`
	DiscountMinor   int64      `json:"discountMinor"`
	DueMinor        int64      `json:"dueMinor"`
	ReceivedMinor   *int64     `json:"receivedMinor,omitempty"`
	ConfirmedAt     *time.Time `json:"confirmedAt,omitempty"`
	ChargingMinutes int32      `json:"chargingMinutes"`
	Release         bool       `json:"release"`
}

const quoteColumns = `id, lot_id, session_id, lane_id, quoted_at, expires_at, currency,
	gross_minor, due_minor, received_minor, confirmed_at, charging_minutes, COALESCE(charging_order_id, '')`

func scanQuote(row *sql.Row) (ExitQuote, string, error) {
	var q ExitQuote
	var order string
	err := row.Scan(&q.ID, &q.LotID, &q.SessionID, &q.LaneID, &q.QuotedAt, &q.ExpiresAt, &q.Currency,
		&q.GrossMinor, &q.DueMinor, &q.ReceivedMinor, &q.ConfirmedAt, &q.ChargingMinutes, &order)
	q.DiscountMinor = q.GrossMinor - q.DueMinor
	q.Release = q.ConfirmedAt != nil
	return q, order, err
}

func (s *Store) QuoteExit(ctx context.Context, lot string, input ExitRequest, chargingEnabled bool) (ExitQuote, error) {
	input.Plate = dbutil.Plate(input.Plate)
	if !dbutil.ValidID(input.LaneID) || (input.SessionID == "") == (input.Plate == "") ||
		(input.SessionID != "" && !dbutil.ValidID(input.SessionID)) ||
		(input.Plate != "" && !dbutil.Text(input.Plate, 32)) {
		return ExitQuote{}, dbutil.ErrInvalid
	}
	return dbutil.LotTransaction(ctx, s.db, lot, func(tx *sql.Tx) (ExitQuote, error) {
		if err := checkLane(ctx, tx, lot, input.LaneID, "exit"); err != nil {
			return ExitQuote{}, err
		}
		var session string
		err := tx.QueryRowContext(ctx, `SELECT id FROM parking_sessions WHERE lot_id = $1
			AND exited_at IS NULL AND (id = NULLIF($2, '')::uuid OR plate = NULLIF($3, ''))`,
			lot, input.SessionID, input.Plate).Scan(&session)
		if err != nil {
			return ExitQuote{}, err
		}
		at := dbutil.Timestamp(time.Now())
		gross, due, currency, redemption, err := priceExit(ctx, tx, lot, session, at, chargingEnabled)
		if err != nil {
			return ExitQuote{}, err
		}
		q, _, err := scanQuote(tx.QueryRowContext(ctx, `INSERT INTO parking_exit_quotes
			(lot_id, session_id, lane_id, quoted_at, expires_at, currency, gross_minor, due_minor, charging_order_id, charging_minutes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), $10) RETURNING `+quoteColumns,
			lot, session, input.LaneID, at, at.Add(quoteLifetime), currency, gross, due, redemption.OrderID, redemption.Minutes))
		return q, err
	})
}

type ExitConfirmation struct {
	QuoteID       string `json:"quoteId"`
	ReceivedMinor *int64 `json:"receivedMinor"`
}

func (s *Store) ConfirmExit(ctx context.Context, lot string, input ExitConfirmation, chargingEnabled bool) (ExitQuote, error) {
	if !dbutil.ValidID(input.QuoteID) || input.ReceivedMinor == nil || *input.ReceivedMinor < 0 {
		return ExitQuote{}, dbutil.ErrInvalid
	}
	return dbutil.LotTransaction(ctx, s.db, lot, func(tx *sql.Tx) (ExitQuote, error) {
		q, order, err := scanQuote(tx.QueryRowContext(ctx, `SELECT `+quoteColumns+` FROM parking_exit_quotes
			WHERE lot_id = $1 AND id = $2`, lot, input.QuoteID))
		if err != nil {
			return ExitQuote{}, err
		}
		if *input.ReceivedMinor != q.DueMinor {
			return ExitQuote{}, fmt.Errorf("%w: received amount must match the quote", dbutil.ErrConflict)
		}
		if q.Release {
			return q, nil
		}
		now := dbutil.Timestamp(time.Now())
		if !now.Before(q.ExpiresAt) {
			return ExitQuote{}, fmt.Errorf("%w: request a new exit quote", dbutil.ErrConflict)
		}
		if err := checkLane(ctx, tx, lot, q.LaneID, "exit"); err != nil {
			return ExitQuote{}, err
		}
		gross, due, currency, redemption, err := priceExit(ctx, tx, lot, q.SessionID, q.QuotedAt, chargingEnabled)
		if errors.Is(err, sql.ErrNoRows) {
			return ExitQuote{}, fmt.Errorf("%w: session is already closed", dbutil.ErrConflict)
		}
		if err != nil {
			return ExitQuote{}, err
		}
		if q.GrossMinor != gross || q.DueMinor != due || q.Currency != currency ||
			order != redemption.OrderID || q.ChargingMinutes != redemption.Minutes {
			return ExitQuote{}, fmt.Errorf("%w: request a new exit quote", dbutil.ErrConflict)
		}
		if redemption.OrderID != "" {
			if err := charging.Redeem(ctx, tx, lot, q.SessionID, redemption); err != nil {
				return ExitQuote{}, err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE parking_sessions SET exit_lane_id = $3, exited_at = $4
			WHERE lot_id = $1 AND id = $2 AND exited_at IS NULL`, lot, q.SessionID, q.LaneID, now); err != nil {
			return ExitQuote{}, err
		}
		q, _, err = scanQuote(tx.QueryRowContext(ctx, `UPDATE parking_exit_quotes SET confirmed_at = $3, received_minor = $4
			WHERE lot_id = $1 AND id = $2 RETURNING `+quoteColumns, lot, q.ID, now, *input.ReceivedMinor))
		return q, err
	})
}

func priceExit(ctx context.Context, tx *sql.Tx, lot, session string, at time.Time, chargingEnabled bool) (
	gross, due int64, currency string, redemption charging.Redemption, err error,
) {
	var tariff billing.Tariff
	var entered time.Time
	var plate string
	var pass bool
	err = tx.QueryRowContext(ctx, `SELECT s.plate, s.entered_at, l.currency, t.free_minutes, t.step_minutes,
			t.step_price_minor, COALESCE(s.monthly_pass_valid, EXISTS (SELECT 1 FROM monthly_passes p
				WHERE p.lot_id = s.lot_id AND p.plate = s.plate AND p.valid_from <= s.entered_at AND p.valid_until > s.entered_at))
		FROM parking_sessions s JOIN parking_lots l ON l.id = s.lot_id
		JOIN tariff_versions t ON t.lot_id = s.lot_id AND t.id = s.tariff_version_id
		WHERE s.lot_id = $1 AND s.id = $2 AND s.exited_at IS NULL`, lot, session).
		Scan(&plate, &entered, &currency, &tariff.FreeMinutes, &tariff.StepMinutes, &tariff.StepPriceMinor, &pass)
	if err != nil {
		return
	}
	baseline, quoteErr := billing.Calculate(tariff, entered, at, 0)
	if quoteErr != nil {
		err = dbutil.ErrConflict
		return
	}
	gross = baseline.AmountMinor
	if pass {
		return
	}
	due = gross
	if chargingEnabled {
		redemption, err = charging.Candidate(ctx, tx, session, charging.Session{
			LotID: lot, Plate: plate, EnteredAt: entered, ExitedAt: at,
		})
		if err != nil || redemption.Minutes == 0 {
			return
		}
		var discounted billing.Quote
		discounted, err = billing.Calculate(tariff, entered, at, redemption.Minutes)
		due = discounted.AmountMinor
	}
	return
}
