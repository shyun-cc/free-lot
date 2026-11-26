package parking

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/shyun-cc/free-lot/internal/dbutil"
)

var (
	Spaces  = dbutil.Table("parking_spaces", "code")
	Lanes   = dbutil.Table("parking_lanes", "code", "direction")
	Tariffs = dbutil.Table("tariff_versions", "effective_from", "free_minutes", "step_minutes", "step_price_minor")
	Passes  = dbutil.Table("monthly_passes", "plate", "valid_from", "valid_until")
)

type SpaceInput struct {
	Code string `json:"code"`
}

type LaneInput struct {
	Code      string `json:"code"`
	Direction string `json:"direction"`
}

type TariffInput struct {
	EffectiveFrom  time.Time `json:"effectiveFrom"`
	FreeMinutes    int32     `json:"freeMinutes"`
	StepMinutes    int32     `json:"stepMinutes"`
	StepPriceMinor int32     `json:"stepPriceMinor"`
}

type PassInput struct {
	Plate      string    `json:"plate"`
	ValidFrom  time.Time `json:"validFrom"`
	ValidUntil time.Time `json:"validUntil"`
}

func (s *Store) SaveSpace(ctx context.Context, lot, id string, value SpaceInput) (json.RawMessage, error) {
	value.Code = strings.TrimSpace(value.Code)
	if !dbutil.Text(value.Code, 64) {
		return nil, dbutil.ErrInvalid
	}
	return Spaces.Save(ctx, s.db, lot, id, value.Code)
}

func (s *Store) SaveLane(ctx context.Context, lot, id string, value LaneInput) (json.RawMessage, error) {
	value.Code = strings.TrimSpace(value.Code)
	if !dbutil.Text(value.Code, 64) ||
		(value.Direction != "entry" && value.Direction != "exit" && value.Direction != "bidirectional") {
		return nil, dbutil.ErrInvalid
	}
	return dbutil.LotTransaction(ctx, s.db, lot, func(tx *sql.Tx) (json.RawMessage, error) {
		return Lanes.Save(ctx, tx, lot, id, value.Code, value.Direction)
	})
}

func (s *Store) SaveTariff(ctx context.Context, lot, _ string, value TariffInput) (json.RawMessage, error) {
	if value.EffectiveFrom.IsZero() || value.FreeMinutes < 0 || value.StepMinutes <= 0 || value.StepPriceMinor < 0 {
		return nil, dbutil.ErrInvalid
	}
	return dbutil.LotTransaction(ctx, s.db, lot, func(tx *sql.Tx) (json.RawMessage, error) {
		return Tariffs.Save(ctx, tx, lot, "", dbutil.Timestamp(value.EffectiveFrom), value.FreeMinutes, value.StepMinutes, value.StepPriceMinor)
	})
}

func (s *Store) SavePass(ctx context.Context, lot, id string, value PassInput) (json.RawMessage, error) {
	value.Plate = dbutil.Plate(value.Plate)
	if !dbutil.Text(value.Plate, 32) || !dbutil.ValidPeriod(value.ValidFrom, value.ValidUntil) {
		return nil, dbutil.ErrInvalid
	}
	return dbutil.LotTransaction(ctx, s.db, lot, func(tx *sql.Tx) (json.RawMessage, error) {
		return Passes.Save(ctx, tx, lot, id, value.Plate, dbutil.Timestamp(value.ValidFrom), dbutil.Timestamp(value.ValidUntil))
	})
}
