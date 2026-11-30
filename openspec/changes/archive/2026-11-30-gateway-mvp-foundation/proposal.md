# Proposal

## Why

平台已有双形态方案与设计文档，但 `server/` 尚无可运行数据面。需要落地首个可验收的 Gateway MVP：OpenAI 兼容 Chat、API Key 鉴权、渠道路由与 OpenAI/Anthropic 适配，以便 SDK 改 Base URL 即可联调，并为后续计费控制台奠基。

## What Changes

- 初始化 `server/` Go module 与 `cmd/gateway` 进程
- 新增 OpenAI 兼容 `POST /v1/chat/completions`（含非流式；流式最小可用）与 `GET /v1/models`、`/healthz`
- 新增下游 API Key Bearer 鉴权（配置/内存存储，Key 仅存哈希）
- 新增渠道抽象：权重/优先级选渠与失败 failover
- 新增上游适配器：OpenAI、Anthropic（经 adapter 包；单测 stub）
- 新增请求级 usage 记录（内存；含 request_id、tokens 占位/上游 usage）
- **非目标**：控制台 `web/`、PostgreSQL/Redis 持久化、完整 USD/CNY 批价出账、Azure/Gemini/Bedrock、多租户 SaaS 完整模型、限流配额完整产品化（可留接口扩展点）

## Capabilities

### New Capabilities

- `gateway-http`：对外 HTTP 数据面（兼容 Chat、模型列表、健康检查、错误映射）
- `api-key-auth`：下游 API Key 鉴权与租户上下文注入
- `channel-routing`：渠道注册、权重/优先级选择与 failover
- `provider-adapters`：OpenAI / Anthropic 协议适配与统一内部模型
- `usage-metering`：请求级用量采集（为后续计费留钩子）

### Modified Capabilities

- （无；仓库尚无已归档主规格）

## Impact

- 代码：`server/**`（`golang-senior`）
- API：新增对外兼容端点
- 依赖：Go 1.22+ 标准库为主；HTTP 客户端调用上游
- 测试：全部上游须可 stub；默认 CI 不打真实外网
- 文档：对齐 PRD M1 / 详设 §3–§8 的 MVP 子集
