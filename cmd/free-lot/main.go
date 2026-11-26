package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/shyun-cc/shw-gf-lib/migrate"

	"github.com/shyun-cc/free-lot/internal/modules/parking"
	"github.com/shyun-cc/free-lot/migrations"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "serve" && args[0] != "migrate") {
		return errors.New("usage: free-lot [serve|migrate]")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	if len(args) == 1 && args[0] == "migrate" {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		migrator, err := migrate.New(migrate.Config{
			FS: migrations.Files, Dialect: migrate.DialectPostgres,
			DB: func() (*sql.DB, error) { return db, nil },
		})
		if err != nil {
			return err
		}
		return migrator.Up(ctx)
	}

	credentials, err := loadAccess(os.Getenv("FREE_LOT_ADMIN_TOKEN"), os.Getenv("FREE_LOT_SCOPED_TOKENS"))
	if err != nil {
		return err
	}
	var chargingEnabled bool
	if value := os.Getenv("FREE_LOT_CHARGING_ENABLED"); value != "" {
		chargingEnabled, err = strconv.ParseBool(value)
		if err != nil {
			return errors.New("FREE_LOT_CHARGING_ENABLED must be true or false")
		}
	}

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := ghttp.GetServer("free-lot")
	server.SetAddr(addr)
	server.SetClientMaxBodySize(16 * 1024)
	server.SetDumpRouterMap(false)
	api{db: db, lots: parking.NewStore(db), access: credentials, chargingEnabled: chargingEnabled}.bind(server)
	server.Run()
	return nil
}
