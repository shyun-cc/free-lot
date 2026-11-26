package parking

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/shyun-cc/shw-gf-lib/migrate"

	"github.com/shyun-cc/free-lot/migrations"
)

func TestLotInput(t *testing.T) {
	got, err := (LotInput{" north ", " North Lot ", " Asia/Shanghai "}).validate()
	if err != nil || got != (LotInput{"NORTH", "North Lot", "Asia/Shanghai"}) {
		t.Fatalf("validate = %#v, %v", got, err)
	}
	for _, input := range []LotInput{
		{"NORTH/1", "North Lot", "UTC"},
		{"NORTH", " ", "UTC"},
		{"NORTH", "North Lot", "Local"},
		{"NORTH", "North Lot", "Unknown/Zone"},
	} {
		if _, err := input.validate(); err != ErrInvalidLot {
			t.Errorf("validate(%#v) error = %v", input, err)
		}
	}
}

func TestPostgresLotIsolation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db := isolatedDB(t, ctx)
	store := NewStore(db)
	north, err := store.Create(ctx, LotInput{"NORTH", "North Lot", "UTC"})
	if err != nil {
		t.Fatal(err)
	}
	south, err := store.Create(ctx, LotInput{"SOUTH", "South Lot", "UTC"})
	if err != nil {
		t.Fatal(err)
	}
	empty, err := store.ListSpaces(ctx, south.ID)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty lot spaces = %#v, %v", empty, err)
	}
	insertID := func(query string, args ...any) string {
		t.Helper()
		var id string
		if err := db.QueryRowContext(ctx, query, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	const spaceSQL = "INSERT INTO parking_spaces (lot_id, code) VALUES ($1, 'A-01') RETURNING id"
	northSpace := insertID(spaceSQL, north.ID)
	southSpace := insertID(spaceSQL, south.ID)
	spaces, err := store.ListSpaces(ctx, north.ID)
	if err != nil || len(spaces) != 1 || spaces[0].ID != northSpace {
		t.Fatalf("north lot spaces = %#v, %v", spaces, err)
	}
	spaces, err = store.ListSpaces(ctx, south.ID)
	if err != nil || len(spaces) != 1 || spaces[0].ID != southSpace {
		t.Fatalf("south lot spaces = %#v, %v", spaces, err)
	}
	if err := store.Delete(ctx, north.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("delete occupied lot error = %v", err)
	}

	const laneSQL = "INSERT INTO parking_lanes (lot_id, code, direction) VALUES ($1, 'N-01', 'entry') RETURNING id"
	northLane := insertID(laneSQL, north.ID)
	southLane := insertID(laneSQL, south.ID)
	const tariffSQL = `INSERT INTO tariff_versions (lot_id, effective_from, free_minutes, step_minutes, step_price_minor)
		VALUES ($1, now(), 10, 15, 200) RETURNING id`
	northTariff := insertID(tariffSQL, north.ID)
	southTariff := insertID(tariffSQL, south.ID)
	const sessionSQL = `INSERT INTO parking_sessions (lot_id, plate, entry_lane_id, space_id, tariff_version_id, entered_at)
		VALUES ($1, 'TEST-1', $2, $3, $4, now()) RETURNING id`
	for _, args := range [][]any{
		{north.ID, southLane, northSpace, northTariff},
		{north.ID, northLane, southSpace, northTariff},
		{north.ID, northLane, northSpace, southTariff},
	} {
		_, err := db.ExecContext(ctx, sessionSQL, args...)
		assertPGCode(t, err, "23503")
	}
	northSession := insertID(sessionSQL, north.ID, northLane, northSpace, northTariff)
	southSession := insertID(sessionSQL, south.ID, southLane, southSpace, southTariff)

	const redeemSQL = `INSERT INTO charging_redemptions (lot_id, session_id, source_order_id, energy_wh, discount_minutes)
		VALUES ($1, $2, $3, 5000, 30)`
	_, err = db.ExecContext(ctx, redeemSQL, north.ID, southSession, "order-1")
	assertPGCode(t, err, "23503")
	if _, err := db.ExecContext(ctx, redeemSQL, north.ID, northSession, "order-1"); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, redeemSQL, south.ID, southSession, "order-1")
	assertPGCode(t, err, "23505")
	_, err = db.ExecContext(ctx, redeemSQL, north.ID, northSession, "order-2")
	assertPGCode(t, err, "23505")
}

func assertPGCode(t *testing.T, err error, want string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != want {
		t.Fatalf("error = %v; want PostgreSQL code %s", err, want)
	}
}

func isolatedDB(t *testing.T, ctx context.Context) *sql.DB {
	t.Helper()
	dsn := os.Getenv("FREE_LOT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("FREE_LOT_TEST_DATABASE_URL is not set")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = admin.Close() })

	schema := fmt.Sprintf("free_lot_test_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})

	cfg.RuntimeParams["search_path"] = schema
	db := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = db.Close() })
	migrator, err := migrate.New(migrate.Config{
		FS: migrations.Files, Dialect: migrate.DialectPostgres,
		DB: func() (*sql.DB, error) { return db, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := migrator.Up(ctx); err != nil {
		t.Fatal(err)
	}
	return db
}
