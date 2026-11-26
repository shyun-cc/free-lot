// Package parking owns parking lots, spaces, lanes and parking sessions.
package parking

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shyun-cc/free-lot/internal/dbutil"
)

var (
	ErrInvalidLot = errors.New("invalid lot code, name or time zone")
	ErrNotFound   = errors.New("parking resource not found")
	ErrConflict   = errors.New("lot code already exists or the lot is in use")
	currencyCode  = regexp.MustCompile(`^[A-Z]{3}$`)
	lotCode       = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{0,31}$`)
)

type LotInput struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	TimeZone string `json:"timeZone"`
	Currency string `json:"currency,omitempty"`
}

func (input LotInput) validate() (LotInput, error) {
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.TimeZone = strings.TrimSpace(input.TimeZone)
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	if !lotCode.MatchString(input.Code) || input.Name == "" || utf8.RuneCountInString(input.Name) > 120 ||
		strings.ContainsRune(input.Name, 0) || input.TimeZone == "" || input.TimeZone == "Local" ||
		(input.Currency != "" && !currencyCode.MatchString(input.Currency)) {
		return LotInput{}, ErrInvalidLot
	}
	if _, err := time.LoadLocation(input.TimeZone); err != nil {
		return LotInput{}, ErrInvalidLot
	}
	return input, nil
}

type Lot struct {
	ID string `json:"id"`
	LotInput
	CreatedAt time.Time `json:"createdAt"`
}

type Space struct {
	ID   string `json:"id"`
	Code string `json:"code"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

const lotColumns = "id, code, name, time_zone, currency, created_at"

func (s *Store) Create(ctx context.Context, input LotInput) (Lot, error) {
	input, err := input.validate()
	if err != nil {
		return Lot{}, err
	}
	return scanLot(s.db.QueryRowContext(ctx, `
		INSERT INTO parking_lots (code, name, time_zone, currency) VALUES ($1, $2, $3, COALESCE(NULLIF($4, ''), 'CNY')) RETURNING `+lotColumns,
		input.Code, input.Name, input.TimeZone, input.Currency))
}

func (s *Store) List(ctx context.Context) ([]Lot, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+lotColumns+" FROM parking_lots ORDER BY code")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lots := []Lot{}
	for rows.Next() {
		lot, err := scanLot(rows)
		if err != nil {
			return nil, err
		}
		lots = append(lots, lot)
	}
	return lots, rows.Err()
}

func (s *Store) Get(ctx context.Context, id string) (Lot, error) {
	return scanLot(s.db.QueryRowContext(ctx, "SELECT "+lotColumns+" FROM parking_lots WHERE id = $1", id))
}

func (s *Store) Update(ctx context.Context, id string, input LotInput) (Lot, error) {
	input, err := input.validate()
	if err != nil {
		return Lot{}, err
	}
	return dbutil.LotTransaction(ctx, s.db, id, func(tx *sql.Tx) (Lot, error) {
		current, err := scanLot(tx.QueryRowContext(ctx, "SELECT "+lotColumns+" FROM parking_lots WHERE id = $1", id))
		if err != nil {
			return Lot{}, err
		}
		if input.Currency != "" && input.Currency != current.Currency {
			return Lot{}, dbutil.ErrConflict
		}
		return scanLot(tx.QueryRowContext(ctx, `
		UPDATE parking_lots SET code = $2, name = $3, time_zone = $4
		WHERE id = $1 RETURNING `+lotColumns,
			id, input.Code, input.Name, input.TimeZone))
	})
}

func (s *Store) Delete(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM parking_lots WHERE id = $1", id)
	if err != nil {
		return lotError(err)
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) ListSpaces(ctx context.Context, lotID string) ([]Space, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT spaces.id, spaces.code FROM parking_lots AS lots
		LEFT JOIN parking_spaces AS spaces ON spaces.lot_id = lots.id
		WHERE lots.id = $1 ORDER BY spaces.code`, lotID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var foundLot bool
	spaces := []Space{}
	for rows.Next() {
		foundLot = true
		var id, code sql.NullString
		if err := rows.Scan(&id, &code); err != nil {
			return nil, err
		}
		if id.Valid {
			spaces = append(spaces, Space{ID: id.String, Code: code.String})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !foundLot {
		return nil, ErrNotFound
	}
	return spaces, nil
}

func scanLot(row interface{ Scan(...any) error }) (Lot, error) {
	var lot Lot
	err := row.Scan(&lot.ID, &lot.Code, &lot.Name, &lot.TimeZone, &lot.Currency, &lot.CreatedAt)
	return lot, lotError(err)
}

func lotError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23505" || pgErr.Code == "23503") {
		return ErrConflict
	}
	return err
}
