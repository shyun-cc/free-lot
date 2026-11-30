package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/shyun-cc/shw-gf-lib/migrate"

	"github.com/shyun-cc/free-lot/internal/modules/parking"
	"github.com/shyun-cc/free-lot/migrations"
)

func main() {
	ctx := setupLogging(context.Background())
	if err := run(ctx, os.Args[1:]); err != nil {
		glog.Errorf(ctx, "free-lot: %v", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) > 1 || (len(args) == 1 && args[0] != "serve" && args[0] != "migrate") {
		return errors.New("usage: free-lot [serve|migrate]")
	}
	command := "serve"
	if len(args) == 1 {
		command = args[0]
	}
	glog.Info(ctx, "starting free-lot", "command", command)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	if command == "migrate" {
		ctx, cancel := context.WithTimeout(ctx, time.Minute)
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

	demoPayments := false
	if value := os.Getenv("FREE_LOT_DEMO_PAYMENTS"); value != "" {
		demoPayments, err = strconv.ParseBool(value)
		if err != nil {
			return errors.New("FREE_LOT_DEMO_PAYMENTS must be true or false")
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
	api{db: db, lots: parking.NewStore(db), access: credentials, chargingEnabled: chargingEnabled, demoPayments: demoPayments}.bind(server)
	if dir := os.Getenv("FREE_LOT_WEB_DIR"); dir != "" {
		if err := bindWebPages(server, dir); err != nil {
			return err
		}
	}
	server.Run()
	return nil
}

func bindWebPages(server *ghttp.Server, dir string) error {
	index := filepath.Join(dir, "index.html")
	if info, err := os.Stat(index); err != nil || info.IsDir() {
		return errors.New("FREE_LOT_WEB_DIR must contain the built web index.html")
	}
	server.BindHandler("GET:/", func(r *ghttp.Request) {
		r.Response.RedirectTo("/admin/", http.StatusFound)
	})
	for _, path := range []string{"/admin/*asset", "/owner/*asset"} {
		server.BindHandler("GET:"+path, func(r *ghttp.Request) {
			if r.GetRouter("asset").String() != "" {
				r.Response.WriteStatus(http.StatusNotFound)
				return
			}
			r.Response.Header().Set("Cache-Control", "no-cache")
			r.Response.ServeFile(index)
		})
	}
	server.AddStaticPath("/assets", filepath.Join(dir, "assets"))
	return nil
}
