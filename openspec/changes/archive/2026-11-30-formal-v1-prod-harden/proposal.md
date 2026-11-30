## Why

PRD V1.0 正式版要求生产硬保障：Key 可轮换、响应泄露告警、用量含耗时与日期筛选、生产强制 PG/Redis、许可到期告警。代码已在 Wave 1 落地，本 change **回溯补齐行为契约**，使主规格与实现对齐。

## What Changes

- API Key 轮换：`POST /api/tenant/keys/{id}/rotate`，旧 hash 宽限期（`key_rotate_grace_hours`，默认 24h）
- Chat 成功路径硬编码 Key 模式扫描 → 告警 `key_leak_suspected`（不落明文）
- Usage 记录增加 `latency_ms`；`GET …/usage?from=&to=`（`YYYY-MM-DD`）
- `deployment.require_persist`：缺 PG/Redis 时生产启动 fail-fast
- 许可 `ExpiresAt` 临近/过期经 alerter 通知
- 控制台：轮换按钮、用量 RangePicker、耗时列；文档升 V1.0 口径

## Capabilities

### New Capabilities

- （无）本 change 加厚既有能力，不新开 catch-all

### Modified Capabilities

- `api-key-auth`：轮换与宽限期鉴权
- `api-key-persistence`：`previous_key_hash` / `grace_until`
- `control-plane-tenant`：rotate API、usage 日期筛选
- `usage-metering`：`latency_ms` 写入与导出
- `alert-rules`：`key_leak_suspected`、`license_expiring_soon` / `license_expired`
- `dual-form`：正式版生产基线 `require_persist`
- `readiness`：与强制持久化相关的启动/就绪语义

## Impact

- `server/internal/infrastructure/authn`、`controlstore`、`risk/leakscan`、`metering`、`license`、`cmd/gateway`
- `web` 令牌页 / 用量页
- Compose `gateway.compose.yaml`、`docs/02` PRD、`docs/03` 双形态部署
- 施工单：`.cursor/plan/20261130-formal-v1.md`

## Note

**Retroactive**：实现与测试已存在；本 change 用于契约回填与 sync/archive，tasks 标为已完成。
