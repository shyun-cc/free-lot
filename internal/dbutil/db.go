package dbutil

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shyun-cc/shw-gf-lib/uuidutil"
)

var (
	ErrInvalid  = errors.New("invalid business data")
	ErrConflict = errors.New("business data conflicts with an existing record or its current state")
)

func ValidID(value string) bool {
	id, err := uuidutil.Empty(value).ParsePtr()
	return err == nil && id != nil && id.String() == value
}

func Text(value string, limit int) bool {
	return value != "" && !strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= limit
}

func Plate(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}

// Timestamp keeps idempotency comparisons at PostgreSQL timestamp precision.
func Timestamp(value time.Time) time.Time {
	return value.UTC().Round(time.Microsecond)
}

func ValidPeriod(from, until time.Time) bool {
	return !from.IsZero() && !until.IsZero() && Timestamp(until).After(Timestamp(from))
}

// LotTransaction serializes state transitions within a lot. A different lot
// can progress independently. All decisions execute under the same row lock.
func LotTransaction[T any](ctx context.Context, db *sql.DB, lotID string, run func(*sql.Tx) (T, error)) (T, error) {
	var zero T
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return zero, err
	}
	defer tx.Rollback()
	var id string
	if err := tx.QueryRowContext(ctx, "SELECT id FROM parking_lots WHERE id = $1 FOR NO KEY UPDATE", lotID).Scan(&id); err != nil {
		return zero, err
	}
	value, err := run(tx)
	if err != nil {
		return zero, err
	}
	if err := tx.Commit(); err != nil {
		return zero, err
	}
	return value, nil
}

type Queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// JSON returns a resource projection built with explicit public field names.
func JSON(ctx context.Context, db Queryer, query string, args ...any) (json.RawMessage, error) {
	var value json.RawMessage
	err := db.QueryRowContext(ctx, query, args...).Scan(&value)
	return value, err
}
