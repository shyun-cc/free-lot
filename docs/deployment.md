---
title: 部署指南
---

# 部署指南

使用仓库自带的 Compose 配置在本机部署。首次启动步骤见[快速开始](quickstart.md)。

- Compose 在 API 启动前应用 PostgreSQL 迁移。
- 在 `.env` 中设置 `FREE_LOT_PORT` 可更改本机访问端口。
- 当前 API 没有身份认证。保持默认的回环地址绑定，在本机访问。

维护已有实例时，先备份 PostgreSQL，再按目标版本的升级说明操作。停止实例时使用 `docker compose down`，这样可以保留数据卷。
