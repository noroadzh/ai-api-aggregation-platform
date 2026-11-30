# 本地依赖：PostgreSQL + Redis

依据 [ADR 0004](../adr/0004-postgres-redis.md) 与 OpenSpec `persistence-postgres-redis`。

## 启动依赖

```bash
cd deploy
docker compose up -d
```

| 服务 | 地址 | 凭据 |
|---|---|---|
| Postgres | `localhost:5432` | `aigw` / `aigw_dev_change_me`，库 `aigw` |
| Redis | `localhost:6379` | 无密码 |

`server/migrations/001_init.sql` 在 Compose 首次初始化时挂载执行；Gateway 启动时若配置了 DSN 会再执行一次（`IF NOT EXISTS` 幂等）。

## 启用 Gateway 持久化

编辑 `server/configs/gateway.local.yaml`（勿提交密钥）：

```yaml
listen_addr: ":8080"
deployment:
  mode: private
postgres:
  dsn: "postgres://aigw:aigw_dev_change_me@127.0.0.1:5432/aigw?sslmode=disable"
redis:
  addr: "127.0.0.1:6379"
rate_limit:
  rpm: 120
# …其余 api_keys / channels 同 example
```

```bash
cd server
go run ./cmd/gateway -config configs/gateway.local.yaml -migrations migrations
curl -s http://127.0.0.1:8080/readyz   # 依赖就绪 → ok
```

未配置 `postgres.dsn` / `redis.addr` 时：用量与限流仍为内存；`/readyz` 直接 200。

## 双形态

- 私有化样例：`server/configs/private.example.yaml`
- SaaS 样例：`server/configs/saas.example.yaml`
- 说明：[双形态部署.md](./双形态部署.md)

## 现状边界

- **已接线：** usage → PG；RPM+TPM 限流 → Redis（或内存）；余额熔断（可选）；`/readyz`；租户硬隔离（控制面谓词）
- **仍内存：** 控制面会话、渠道、Key 元数据（后续 change 再迁库）
