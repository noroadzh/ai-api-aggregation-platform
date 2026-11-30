# 令牌治理 C（对齐 NewAPI 行为，不抄代码）

## 目标
令牌列表可见用量；可配额度/模型/IP/过期/启停；数据面强拦截。

## API
- `GET /api/tenant/keys`：附带 `used_*`、`last_used_at`、管控字段
- `POST /api/tenant/keys`：创建时写管控字段
- `PATCH /api/tenant/keys/{id}`：更新名称/额度/模型/IP/过期/status(active|disabled)
- 吊销仍用现有 revoke

## 字段（APIKeyView）
- `max_requests` / `max_tokens` / `max_amount_micro`（0=不限）
- `allowed_models` / `allowed_ips` / `expires_at`
- 统计：`used_requests` / `used_tokens` / `used_amount_micro` / `last_used_at`

## 数据面
- 鉴权：disabled/revoked 拒绝；过期拒绝；模型/IP 已有钩子补齐创建路径
- 预算：`key:{id}` scope，与租户/项目预算叠加（任一超限拒绝）
- settle 时 Commit key scope；金额额度按 sell_micro 累计另计（KeyQuota）

## 前端
令牌页展示统计；创建/编辑 Modal 含上述控件。

## 验收
- [x] 单测：创建带模型限制、PATCH 停用、金额额度；`go test ./...`
- [x] web build；令牌页展示 used_* 与编辑控件
