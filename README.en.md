# Free Lot

[简体中文](./README.md) | English | [繁體中文](./README.zh-TW.md)

Free Lot is a self-hosted parking management system. A single installation manages multiple lots, including property records, time-bound vehicle and space assignments, lanes, tariffs, and monthly passes. Trusted gate adapters record entries and confirm exits. An optional charging module applies discounts from settled orders. Reports summarize traffic and amounts for authorized lots.

## Run locally

With Docker Compose v2 and OpenSSL installed, run:

```sh
export FREE_LOT_ADMIN_TOKEN="$(openssl rand -hex 32)"
docker compose up --build -d
curl -fsS --retry 5 --retry-connrefused http://127.0.0.1:8080/health
curl -fsS http://127.0.0.1:8080/api/v1/lots \
  -H "Authorization: Bearer $FREE_LOT_ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"code":"NORTH","name":"North Lot","timeZone":"UTC"}'
```

Compose applies migrations to PostgreSQL 18 before starting the API on loopback. Keep the administrator token for subsequent requests. See the [deployment guide and PostgreSQL 17 upgrade steps](docs/deployment.md) and the [API user manual](docs/api.md), both in Simplified Chinese.

## Develop

Use Go 1.25.7 or later and a C compiler for the migration library. For an existing PostgreSQL 18 development server, set `DATABASE_URL` and `FREE_LOT_ADMIN_TOKEN`.

```sh
go run ./cmd/free-lot migrate
go run ./cmd/free-lot serve
```

Run `go vet ./...` and `go test ./...`. To include PostgreSQL integration tests, point `FREE_LOT_TEST_DATABASE_URL` at a disposable PostgreSQL 18 database.

## License

[GNU AGPL 3.0](LICENSE).
