---
title: 部署指南
---

# 部署指南

使用仓库自带的 Docker Compose 配置在本机部署。首次启动见[快速开始](quickstart.md)。Compose 在 API 启动前应用 PostgreSQL 18 迁移，默认只在本机回环地址提供 API、管理后台和车主服务。开放远程访问时，请通过受控的 HTTPS 反向代理提供服务。

| 配置 | 用途 |
| --- | --- |
| `FREE_LOT_ADMIN_TOKEN` | 管理员凭据。用 `openssl rand -hex 32` 生成并妥善保存，至少 32 个字符且不含空白 |
| `FREE_LOT_SCOPED_TOKENS` | 可选，由 JSON 数组提供。每项包含独立生成的 `token`、`role` 和授权车场 UUID 数组 `lotIds` |
| `FREE_LOT_CHARGING_ENABLED` | 可选，设为 `true` 开启充电模块，默认为 `false` |
| `FREE_LOT_DEMO_PAYMENTS` | 可选，设为 `true` 供车主确认演示账单，默认为 `false` |
| `FREE_LOT_PORT` | 可选，默认 `8080` |

在本机部署可把配置保存在权限受限的 `.env` 文件中。先用管理员凭据创建或列出车场取得 UUID，再配置各适配器的授权范围。将各凭据分别交给对应的操作程序或适配器。变更配置后，运行 `docker compose up -d --force-recreate app` 重启应用容器。角色及接口见[API 使用手册](api.md)。

管理后台使用管理员或 `operator` 凭据。车主使用 `owner` 凭据，每项 `lotIds` 只填一个车场 UUID，并填写 `plate`。请为每个车场和车牌的组合单独生成凭据，经受控渠道交付。网页凭据保存在当前页面内存中，刷新整个页面后需要重新输入。

## 从 PostgreSQL 17 迁移

已有里程碑 1 数据的实例需要迁移数据库。安排停机，先使用旧版本 Compose 配置停止应用并备份 PostgreSQL 17。

```sh
docker compose stop app
docker compose exec -T db pg_dump -Fc -U free_lot -d free_lot > free-lot-pg17.dump
docker compose down
```

升级源码和配置后，先启动 PostgreSQL 18 并恢复备份，再启动迁移和应用。

```sh
docker compose up -d --wait db
docker compose exec -T db pg_restore --exit-on-error -U free_lot -d free_lot < free-lot-pg17.dump
docker compose up --build -d
```

确认健康检查和车场列表后，再归档旧备份及 PostgreSQL 17 数据卷。停止实例使用 `docker compose down`，可保留当前数据卷。
