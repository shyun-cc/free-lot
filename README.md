# 自由泊

简体中文 | [English](./README.en.md) | [繁體中文](./README.zh-TW.md)

自由泊是一套可自行部署的停车管理系统。一次部署可管理多个停车场，各车场独立配置车位、道闸车道、费率、月卡和收款账户。系统支持跨车场汇总报表，以及全系统共享的黑名单和 VIP 规则。

## v0.1 里程碑 1

基于 GoFrame 与 PostgreSQL，提供车场增删改查、按车场查询车位、数据库迁移，以及带测试的计费与充电减免规则。

[用户使用手册](docs/index.md)

## 本地运行

```sh
docker compose up --build -d
curl -fsS --retry 5 --retry-connrefused http://127.0.0.1:8080/health
curl -fsS http://127.0.0.1:8080/api/v1/lots \
  -H 'Content-Type: application/json' \
  -d '{"code":"NORTH","name":"北区停车场","timeZone":"Asia/Shanghai"}'
curl -fsS http://127.0.0.1:8080/api/v1/lots
```

Compose 会先执行迁移，再启动 API。开发版 API 暂无身份认证，仅发布到本机回环地址。

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| GET | `/health` | 检查数据库连接 |
| GET、POST | `/api/v1/lots` | 列出或新增车场 |
| GET、PUT、DELETE | `/api/v1/lots/{lotID}` | 查询、更新或删除车场 |
| GET | `/api/v1/lots/{lotID}/spaces` | 查询该车场的车位 |

## 开发

安装 Go 1.25.7 或更新版本及 C 编译器。使用已有开发 PostgreSQL 时，设置 `DATABASE_URL`，然后执行：

```sh
go run ./cmd/free-lot migrate
go run ./cmd/free-lot serve
```

运行 `go vet ./...` 和 `go test ./...`。将 `FREE_LOT_TEST_DATABASE_URL` 指向可丢弃的 PostgreSQL 测试数据库，可一并执行迁移与车场隔离集成测试。

## 许可证

[GNU AGPL 3.0](LICENSE)。
