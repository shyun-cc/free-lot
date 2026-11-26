# 自由泊

[简体中文](./README.md) | [English](./README.en.md) | 繁體中文

自由泊是一套可自行部署的停車管理系統。一次部署可管理多個停車場，各場區獨立設定車位、柵欄機車道、費率、月票及收款帳戶。系統支援跨場區彙整報表，以及全系統共用的黑名單與 VIP 規則。

## v0.1 里程碑 1

以 GoFrame 與 PostgreSQL 為基礎，提供停車場新增、查詢、更新及刪除、依場區查詢車位、資料庫遷移，以及具備測試的計費與充電折抵規則。

[使用手冊（簡體中文）](docs/index.md)

## 本機執行

```sh
docker compose up --build -d
curl -fsS --retry 5 --retry-connrefused http://127.0.0.1:8080/health
curl -fsS http://127.0.0.1:8080/api/v1/lots \
  -H 'Content-Type: application/json' \
  -d '{"code":"NORTH","name":"北區停車場","timeZone":"Asia/Taipei"}'
curl -fsS http://127.0.0.1:8080/api/v1/lots
```

Compose 先執行資料庫遷移，再啟動 API。開發版 API 尚未提供身分驗證，僅發佈於本機回送位址。

| 方法 | 路徑 | 用途 |
| --- | --- | --- |
| GET | `/health` | 檢查資料庫連線 |
| GET、POST | `/api/v1/lots` | 列出或新增停車場 |
| GET、PUT、DELETE | `/api/v1/lots/{lotID}` | 查詢、更新或刪除停車場 |
| GET | `/api/v1/lots/{lotID}/spaces` | 查詢該停車場的車位 |

## 開發

安裝 Go 1.25.7 或更新版本及 C 編譯器。若使用既有的開發 PostgreSQL，請設定 `DATABASE_URL`，再執行：

```sh
go run ./cmd/free-lot migrate
go run ./cmd/free-lot serve
```

執行 `go vet ./...` 和 `go test ./...`。將 `FREE_LOT_TEST_DATABASE_URL` 指向可丟棄的 PostgreSQL 測試資料庫，即可一併執行遷移及場區隔離整合測試。

## 授權

[GNU AGPL 3.0](LICENSE)。
