# 自由泊

简体中文 | [English](./README.en.md) | [繁體中文](./README.zh-TW.md)

自由泊是一款可自行部署的多车场停车管理系统。一套系统可维护多个车场的物业档案、车辆与车位有效期绑定、车道、费率和月卡。可信道闸适配器登记入场并确认放行。可选充电模块接收已结算订单并计算优惠，报表按授权车场汇总车流和金额。

## 本机运行

安装 Docker Compose v2 和 OpenSSL 后，执行以下命令。

```sh
export FREE_LOT_ADMIN_TOKEN="$(openssl rand -hex 32)"
docker compose up --build -d
curl -fsS --retry 5 --retry-connrefused http://127.0.0.1:8080/health
curl -fsS http://127.0.0.1:8080/api/v1/lots \
  -H "Authorization: Bearer $FREE_LOT_ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"code":"NORTH","name":"北区停车场","timeZone":"Asia/Shanghai"}'
```

Compose 先迁移 PostgreSQL 18，再在本机回环地址启动 API。请保留管理员凭据供后续请求使用。参阅[部署指南与 PostgreSQL 17 升级步骤](docs/deployment.md)和[API 使用手册](docs/api.md)。

## 开发

安装 Go 1.25.7 或以上版本，以及迁移库所需的 C 编译器。使用已有 PostgreSQL 18 开发库时，设置 `DATABASE_URL` 和 `FREE_LOT_ADMIN_TOKEN`。

```sh
go run ./cmd/free-lot migrate
go run ./cmd/free-lot serve
```

运行 `go vet ./...` 和 `go test ./...`。使用临时 PostgreSQL 18 数据库并设置 `FREE_LOT_TEST_DATABASE_URL` 后，测试还会覆盖数据库集成场景。

## 许可证

[GNU AGPL 3.0](LICENSE)。
