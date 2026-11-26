# Free Lot

[简体中文](./README.md) | English | [繁體中文](./README.zh-TW.md)

Free Lot is a self-hosted parking management system. One installation can manage multiple parking lots. Spaces, gate lanes, tariffs, monthly passes, and collection accounts belong to individual lots. Reporting can aggregate across lots, and blacklist and VIP rules can apply across the installation.

## v0.1 Milestone 1

The GoFrame and PostgreSQL foundation includes lot CRUD, a lot-scoped space list, database migrations, and tested fee and charging discount rules.

[User guide (Simplified Chinese)](docs/index.md)

## Run locally

```sh
docker compose up --build -d
curl -fsS --retry 5 --retry-connrefused http://127.0.0.1:8080/health
curl -fsS http://127.0.0.1:8080/api/v1/lots \
  -H 'Content-Type: application/json' \
  -d '{"code":"NORTH","name":"North Lot","timeZone":"UTC"}'
curl -fsS http://127.0.0.1:8080/api/v1/lots
```

Compose runs the schema migrations before starting the API. The development API has no authentication and is published only on loopback.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/health` | Check the database connection |
| GET, POST | `/api/v1/lots` | List or create lots |
| GET, PUT, DELETE | `/api/v1/lots/{lotID}` | Read, replace, or delete a lot |
| GET | `/api/v1/lots/{lotID}/spaces` | List spaces in that lot |

## Develop

Install Go 1.25.7 or newer and a C compiler for the migration library. To use an existing development PostgreSQL server, set `DATABASE_URL`, then run:

```sh
go run ./cmd/free-lot migrate
go run ./cmd/free-lot serve
```

Run `go vet ./...` and `go test ./...`. Set `FREE_LOT_TEST_DATABASE_URL` to a disposable PostgreSQL database to also run the migration and lot isolation integration test.

## License

[GNU AGPL 3.0](LICENSE).
