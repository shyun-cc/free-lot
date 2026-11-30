# 自由泊

[简体中文](./README.md) | [English](./README.en.md) | 繁體中文

自由泊是一套可自行部署的多停車場管理系統。一套系統可維護多個停車場的物業資料、車輛與車位的有效期綁定、車道、費率和月卡。受信任的柵欄機介接程式登記入場並確認放行。選用的充電模組接收已結算訂單並計算折抵，報表按授權車場彙整車流和金額。

## 在本機執行

安裝 Docker Compose v2 和 OpenSSL 後，執行以下指令。

```sh
export FREE_LOT_ADMIN_TOKEN="$(openssl rand -hex 32)"
docker compose up --build -d
curl -fsS --retry 5 --retry-connrefused http://127.0.0.1:8080/health
curl -fsS http://127.0.0.1:8080/api/v1/lots \
  -H "Authorization: Bearer $FREE_LOT_ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"code":"NORTH","name":"北區停車場","timeZone":"Asia/Taipei"}'
```

Compose 先遷移 PostgreSQL 18，再於本機迴路位址啟動網頁和 API。開啟 `http://127.0.0.1:8080/admin/` 並輸入管理員憑證。車主可進入 `http://127.0.0.1:8080/owner/`，使用營運方提供的車牌及憑證。試用方式請參閱[網頁使用手冊](docs/web.md)。請參閱[部署指南與 PostgreSQL 17 升級步驟](docs/deployment.md)及 [API 使用手冊](docs/api.md)，兩份文件均為簡體中文。

## 開發

安裝 Go 1.25.7 或以上版本，以及遷移程式庫所需的 C 編譯器。使用既有 PostgreSQL 18 開發資料庫時，設定 `DATABASE_URL` 和 `FREE_LOT_ADMIN_TOKEN`。

```sh
go run ./cmd/free-lot migrate
go run ./cmd/free-lot serve
```

`serve` 和 `migrate` 從第一筆日誌起輸出單行 JSON。API 錯誤回應的 `traceId` 對應日誌中的 `id`。

安裝 Node.js 24 後，在 `web/` 執行 `npm ci` 和 `npm run dev`。開發伺服器將 `/api` 轉送至本機 8080 連接埠。前端檢查為 `npm run lint`、`npm run typecheck` 和 `npm run build`。直接執行 Go 服務並提供正式網頁時，請將 `FREE_LOT_WEB_DIR` 設為建置產生的 `web/dist` 絕對路徑。

執行 `go vet ./...` 和 `go test ./...`。使用暫用 PostgreSQL 18 資料庫並設定 `FREE_LOT_TEST_DATABASE_URL` 後，測試也會涵蓋資料庫整合情境。

## 授權

[GNU AGPL 3.0](LICENSE)。
