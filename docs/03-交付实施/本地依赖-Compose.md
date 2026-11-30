# 本地依赖：PostgreSQL + Redis

依据 [ADR 0004](../adr/0004-postgres-redis.md)。

## 启动

```bash
cd deploy
docker compose up -d
```

默认：

| 服务 | 地址 | 凭据 |
|---|---|---|
| Postgres | `localhost:5432` | `aigw` / `aigw_dev_change_me`，库 `aigw` |
| Redis | `localhost:6379` | 无密码 |

初始化 SQL：[`server/migrations/001_init.sql`](../../server/migrations/001_init.sql)（Compose 首次启动挂载执行）。

## 现状

Gateway **尚未**强制连接 PG/Redis（控制面仍为进程内存）。下一片 OpenSpec `persistence-postgres-redis` 将接线。

生产密钥与密码务必替换；勿提交真实 `.env`。
