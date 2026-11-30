# gateway-http Specification

## Purpose

对外暴露 OpenAI 兼容的 HTTP 数据面入口，提供 Chat Completions、模型列表与健康检查，并将错误映射为稳定客户可见形态。

## Requirements

### Requirement: OpenAI-compatible chat completions

系统 SHALL 接受 `POST /v1/chat/completions`，请求与成功响应体兼容 OpenAI Chat Completions JSON 形态（含 `model`、`messages`、`choices`）。系统 MUST 在响应头返回 `X-Request-Id`。

#### Scenario: Non-streaming chat success

- **WHEN** 客户端携带有效 API Key 以非流式方式调用 `POST /v1/chat/completions` 且存在可用渠道
- **THEN** 系统返回 HTTP 200 与 OpenAI 兼容 JSON，并包含非空 `X-Request-Id`

#### Scenario: Missing authorization

- **WHEN** 客户端未提供 `Authorization: Bearer` 头调用 Chat 接口
- **THEN** 系统返回 HTTP 401，body 含错误码 `invalid_api_key`

### Requirement: Streaming chat minimum support

系统 SHALL 支持请求字段 `stream=true` 时以 SSE（`text/event-stream`）返回增量 chunk，并以 `[DONE]` 结束。

#### Scenario: Streaming chat success

- **WHEN** 有效 Key 请求 `stream=true` 且上游（或 stub）成功
- **THEN** 响应 Content-Type 为 `text/event-stream`，至少包含一个 data chunk 与结束标记 `[DONE]`

### Requirement: Models list

系统 SHALL 提供 `GET /v1/models`，返回当前配置下对调用方可见的模型别名列表（OpenAI `data[]` 形态）。

#### Scenario: List configured aliases

- **WHEN** 有效 Key 调用 `GET /v1/models`
- **THEN** 返回 HTTP 200，`data` 数组包含已配置的模型别名 id

### Requirement: Liveness health

系统 SHALL 提供 `GET /healthz`，在进程存活时返回 HTTP 200。

#### Scenario: Process alive

- **WHEN** 任意客户端调用 `GET /healthz`
- **THEN** 系统返回 HTTP 200（无需 API Key）

### Requirement: No available channel error

当鉴权通过但无可用上游渠道时，系统 MUST 返回 HTTP 503，错误码 `no_available_channel`。

#### Scenario: All channels disabled

- **WHEN** 有效 Key 发起 Chat 但候选渠道均为不可用
- **THEN** 系统返回 HTTP 503 与错误码 `no_available_channel`


### Requirement: Optional non-stream response cache

当 `cache.ttl_seconds` > 0 时，系统 SHALL 对非流式 Chat 按租户+模型+messages 指纹缓存成功响应；命中时返回缓存体并设置 `X-Cache: HIT`，未命中设置 `X-Cache: MISS`（在写入缓存后）。流式请求 MUST NOT 使用该缓存。

#### Scenario: Cache hit

- **WHEN** 相同租户与相同 Chat 请求体在 TTL 内再次非流式调用
- **THEN** 响应头含 `X-Cache: HIT` 且不重复依赖上游完成（允许跳过上游）

### Requirement: Image edits and audio speech endpoints

系统 SHALL 提供 OpenAI 兼容的 `POST /v1/images/edits` 与 `POST /v1/audio/speech`，在配置了可用 OpenAI 类渠道时转发上游；鉴权与错误映射与现有 embeddings/images 一致。

#### Scenario: Speech requires auth

- **WHEN** 未带 API Key 调用 `POST /v1/audio/speech`
- **THEN** 返回 HTTP 401 `invalid_api_key`

### Requirement: Explainable routing debug headers

当请求带 `X-Debug-Routing: 1` 时，Chat 成功响应 MUST 包含 `X-Routing-Strategy`、`X-Routing-Channel`、`X-Routing-Candidates`（有序候选 channel id）。

#### Scenario: Debug headers on success

- **WHEN** 带调试头的非流式 Chat 成功
- **THEN** 响应含上述三个头且 Channel 为实际选用渠道
