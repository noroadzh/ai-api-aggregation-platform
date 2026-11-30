# 本地依赖与一键 Compose

依据 [ADR 0004](../adr/0004-postgres-redis.md)。

## 一键全栈（推荐）

```bash
cd deploy
docker compose up -d --build
```

| 服务 | 地址 | 说明 |
|---|---|---|
| Gateway + 控制台 | `http://localhost:8080` | 健康检查 `/healthz`，就绪 `/readyz`，指标 `/metrics` |
| Postgres | `localhost:5432` | `aigw` / `aigw_dev_change_me`，库 `aigw` |
| Redis | `localhost:6379` | 无密码 |

演示账号：`admin` / `admin-demo`，`user` / `user-demo`。

### 环境变量（覆盖配置）

| 变量 | 作用 |
|---|---|
| `AIGW_POSTGRES_DSN` | Postgres DSN |
| `AIGW_REDIS_ADDR` | Redis 地址 |
| `AIGW_SECRETS_KEK` | 渠道密钥加密 KEK |
| `AIGW_OIDC_ALLOW_DEV_BYPASS` | `0/1`，生产必须 `0` |
| `AIGW_EXPOSE_VERIFY_TOKEN` | `0/1`，生产必须 `0`（验证码勿回显） |

### 持久化验收

```bash
chmod +x scripts/acceptance-persist.sh
BASE=http://127.0.0.1:8080 ./scripts/acceptance-persist.sh
# 按脚本提示重启 gateway 容器后再 login 同一用户
docker compose -f deploy/docker-compose.yml restart gateway
```

## 仅依赖（本机跑 Gateway）

```bash
cd deploy
docker compose up -d postgres redis
cp server/configs/gateway.local.example.yaml server/configs/gateway.local.yaml
cd server
go run ./cmd/gateway -config configs/gateway.local.yaml -migrations migrations -web ../web/dist
```

## 双形态

- 私有化样例：`server/configs/private.example.yaml`
- SaaS 样例：`server/configs/saas.example.yaml`
- 说明：[双形态部署.md](./双形态部署.md)

## 可选 Profile

```bash
# OIDC IdP（Keycloak）— 见 OIDC-Keycloak联调.md
docker compose --profile oidc up -d keycloak

# Prometheus + Grafana 样例仪表盘
docker compose --profile observe up -d
```

## 现状边界

- **已接线：** 用户 / API Key / 账单 / 渠道元数据与密文 / 充值码（有 DSN）；RPM+TPM；**会话 Redis**（有 `AIGW_REDIS_ADDR`）；`/readyz`
- **OIDC：** discovery + JWKS 校验 id_token；Keycloak profile 见 [OIDC-Keycloak联调](./OIDC-Keycloak联调.md)
- **安全默认：** Compose 关闭 OIDC dev bypass 与 verify_token 回显
