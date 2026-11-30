# Design

## Context

见 `proposal.md` Why。仓库 `server/` 为空目录骨架；详设与概设已定义包边界与 R-1～R-8。本 change 只做数据面 MVP 内存配置版，不引入 PG/Redis，以便无外部依赖即可 `go test`。

## Goals / Non-Goals

**Goals**

- 可运行的 `cmd/gateway`，标准库 `net/http`
- 接口化：`Authn`、`Router`、`Adapter`、`Meter`，便于 stub 测试
- YAML/环境配置加载 API Key（明文仅启动时读入并哈希）、模型别名、渠道

**Non-Goals（设计层）**

- 控制面进程、`web/` 脚手架
- 真实余额扣减与 FX
- 生产级限流器（可留空实现或 no-op）

## Decisions

1. **模块路径** `github.com/noroadzh/ai-api-aggregation-platform/server`  
   - 与 GitHub 仓库对齐。

2. **配置驱动内存仓储（MVP）**  
   - 启动读 `configs/gateway.example.yaml`（或 `GATEWAY_CONFIG`）  
   - 后续再换 PG；接口先稳住。  
   - 备选：SQLite — 否决，增加依赖且本期不需要持久化。

3. **HTTP：标准库 + 薄路由**  
   - 避免过早引入框架；流式用 `Flusher`。

4. **选渠：priority 组内加权随机**  
   - 符合详设 MVP；评分路由留 P1。

5. **Anthropic 对外仍 OpenAI 形态**  
   - 适配器内映射，降低客户改造。

6. **测试注入 HTTP Transport**  
   - 对 adapter 注入 `http.RoundTripper` 或自定义 `base_url` 指向 `httptest.Server`。

## Risks / Trade-offs

- [内存配置无热更新] → 进程重启；文档标明
- [流式与 Anthropic 映射边界复杂] → MVP 先保证非流式完整 + 流式最小路径（OpenAI 渠道优先流式）
- [无 ready 依赖检查] → `/readyz` 可先等同 `/healthz` 或返回 200 并注明暂无外部依赖

## Migration Plan

- 本地：`go run ./cmd/gateway -config configs/gateway.example.yaml`
- 回滚：停止进程；无数据迁移

## Open Questions

- 流式 Anthropic 完整 SSE 映射深度：本 change 允许 Anthropic 渠道在 `stream=true` 时返回 501 或降级说明；优先实现 OpenAI 流式。
