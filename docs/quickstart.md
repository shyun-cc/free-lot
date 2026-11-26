---
title: 快速开始
---

# 快速开始

安装 Docker、Docker Compose v2 和 OpenSSL，从 [GitHub 仓库](https://github.com/shyun-cc/free-lot) 获取源码，再在源码根目录执行以下命令。

```sh
export FREE_LOT_ADMIN_TOKEN="$(openssl rand -hex 32)"
docker compose up --build -d
curl -fsS --retry 5 --retry-connrefused http://127.0.0.1:8080/health

curl -fsS http://127.0.0.1:8080/api/v1/lots \
  -H "Authorization: Bearer $FREE_LOT_ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"code":"NORTH","name":"北区停车场","timeZone":"Asia/Shanghai"}'
curl -fsS http://127.0.0.1:8080/api/v1/lots \
  -H "Authorization: Bearer $FREE_LOT_ADMIN_TOKEN"
```

启动失败时，运行 `docker compose ps -a` 和 `docker compose logs` 查看服务状态与日志。完成试用后，运行 `docker compose down` 停止服务并保留数据卷。

参阅[部署指南](deployment.md)配置持久凭据和端口，参阅[API 使用手册](api.md)维护物业档案、处理停车进出和查询报表。
