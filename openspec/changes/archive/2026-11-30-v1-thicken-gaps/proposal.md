## Why

V1 Wave1/2 主路径已齐，但价目热更新不落库、路由策略可观测不足、仅有项目级子账号、缺 TLS 证书到期告警、多模态子集偏窄。本 change 按产品缺口加厚，不扩大到 Agent/语义缓存等非目标。

## What Changes

- 价目表 CRUD 结果持久化到 Postgres（有 DSN 时），重启后仍生效
- 路由策略运营可读可改（admin API + 控制台），渠道延迟进入 hybrid/stability 可观测评分
- 部门（department）实体：用户/项目可归属部门；部门子账号会话过滤项目与 Key
- TLS 证书文件到期检查与告警（`cert_expiring_soon` / `cert_expired`）
- 多模态补齐：`POST /v1/images/edits`、`POST /v1/audio/speech`（OpenAI 兼容代理）

## Capabilities

### New Capabilities

- （无）

### Modified Capabilities

- `billing-pricing`：价目持久化
- `channel-routing`：策略 API + 延迟评分
- `control-plane-admin`：routing 配置接口
- `user-auth` / `control-plane-tenant`：部门子账号
- `alert-rules`：证书到期告警
- `gateway-http` / `provider-adapters`：images edits、audio speech

## Impact

- `server`：migrations、controlstore、routing/health、license 旁路的 cert check、openai adapter、httpserver、main
- `web`：价目无需大改；路由策略设置；部门管理；文档接入指南边界
- 施工单：`.cursor/plan/20261130-v1-thicken-gaps.md`
