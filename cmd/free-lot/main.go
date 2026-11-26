package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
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

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := ghttp.GetServer("free-lot")
	server.SetAddr(addr)
	server.SetClientMaxBodySize(16 * 1024)
	server.SetDumpRouterMap(false)
	api{db: db, lots: parking.NewStore(db)}.bind(server)
	server.Run()
	return nil
}
