package property

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/shyun-cc/free-lot/internal/dbutil"
)

type Building struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Unit struct {
	BuildingID string `json:"buildingId"`
	Code       string `json:"code"`
}

type Occupant struct {
	UnitID string `json:"unitId"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
}

type Vehicle struct {
	OccupantID string `json:"occupantId"`
	Plate      string `json:"plate"`
}

type Binding struct {
	VehicleID  string    `json:"vehicleId"`
	SpaceID    string    `json:"spaceId"`
	ValidFrom  time.Time `json:"validFrom"`
	ValidUntil time.Time `json:"validUntil"`
}

type Store struct{ DB *sql.DB }

// The resource catalogs are defined in code. Table names and projections
// are never taken from an HTTP request.
var (
	Buildings = dbutil.Table("property_buildings", "code", "name")
	Units     = dbutil.Table("property_units", "building_id", "code")
	Occupants = dbutil.Table("property_occupants", "unit_id", "kind", "name")
	Vehicles  = dbutil.Table("property_vehicles", "occupant_id", "plate")
	Bindings  = dbutil.Table("property_space_bindings", "vehicle_id", "space_id", "valid_from", "valid_until")
)

func (s Store) SaveBuilding(ctx context.Context, lot, id string, value Building) (json.RawMessage, error) {
	value.Code, value.Name = strings.TrimSpace(value.Code), strings.TrimSpace(value.Name)
	if !dbutil.Text(value.Code, 64) || !dbutil.Text(value.Name, 120) {
		return nil, dbutil.ErrInvalid
	}
	return Buildings.Save(ctx, s.DB, lot, id, value.Code, value.Name)
}

func (s Store) SaveUnit(ctx context.Context, lot, id string, value Unit) (json.RawMessage, error) {
	value.Code = strings.TrimSpace(value.Code)
	if !dbutil.ValidID(value.BuildingID) || !dbutil.Text(value.Code, 64) {
		return nil, dbutil.ErrInvalid
	}
	return Units.Save(ctx, s.DB, lot, id, value.BuildingID, value.Code)
}

func (s Store) SaveOccupant(ctx context.Context, lot, id string, value Occupant) (json.RawMessage, error) {
	value.Name = strings.TrimSpace(value.Name)
	if !dbutil.ValidID(value.UnitID) || (value.Kind != "resident" && value.Kind != "merchant") || !dbutil.Text(value.Name, 120) {
		return nil, dbutil.ErrInvalid
	}
	return Occupants.Save(ctx, s.DB, lot, id, value.UnitID, value.Kind, value.Name)
}

func (s Store) SaveVehicle(ctx context.Context, lot, id string, value Vehicle) (json.RawMessage, error) {
	value.Plate = dbutil.Plate(value.Plate)
	if !dbutil.ValidID(value.OccupantID) || !dbutil.Text(value.Plate, 32) {
		return nil, dbutil.ErrInvalid
	}
	return Vehicles.Save(ctx, s.DB, lot, id, value.OccupantID, value.Plate)
}

func (s Store) SaveBinding(ctx context.Context, lot, id string, value Binding) (json.RawMessage, error) {
	if !dbutil.ValidID(value.VehicleID) || !dbutil.ValidID(value.SpaceID) || !dbutil.ValidPeriod(value.ValidFrom, value.ValidUntil) {
		return nil, dbutil.ErrInvalid
	}
	from, until := dbutil.Timestamp(value.ValidFrom), dbutil.Timestamp(value.ValidUntil)
	return dbutil.LotTransaction(ctx, s.DB, lot, func(tx *sql.Tx) (json.RawMessage, error) {
		var overlaps bool
		err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM property_space_bindings
				WHERE lot_id = $1 AND id IS DISTINCT FROM NULLIF($2, '')::uuid
				AND (vehicle_id = $3 OR space_id = $4)
				AND valid_from < $6 AND valid_until > $5)`, lot, id, value.VehicleID, value.SpaceID, from, until).Scan(&overlaps)
		if err != nil {
			return nil, err
		}
		if overlaps {
			return nil, dbutil.ErrConflict
		}
		return Bindings.Save(ctx, tx, lot, id, value.VehicleID, value.SpaceID, from, until)
	})
}
