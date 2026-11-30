# provider-adapters Specification

## Purpose

将统一内部 Chat 请求转换为 OpenAI 与 Anthropic 上游协议，并仅通过适配器访问上游（遵守 R-1）。

## Requirements

### Requirement: Adapter-only upstream access

所有对上游供应商的 HTTP 调用 MUST 经由 provider adapter 接口；业务 handler 与路由逻辑 MUST NOT 直接拼装供应商专有请求。

#### Scenario: Chat goes through adapter

- **WHEN** 路由选中某渠道并发起 Chat
- **THEN** 实际上游调用由该渠道 `provider_type` 对应的 adapter 执行

### Requirement: OpenAI provider adapter

系统 SHALL 提供 OpenAI Chat Completions 适配器，能将统一请求发往配置的 `base_url` 并解析响应（含 usage，若上游返回）。

#### Scenario: OpenAI adapter success with stub

- **WHEN** 渠道类型为 openai 且 stub 上游返回合法 Chat 响应
- **THEN** 客户端收到兼容的成功响应

### Requirement: Anthropic provider adapter

系统 SHALL 提供 Anthropic Messages 适配器，将统一 messages 转换为 Anthropic 请求，并将响应映射回 OpenAI 兼容对外形态。

#### Scenario: Anthropic adapter maps to OpenAI-shaped response

- **WHEN** 渠道类型为 anthropic 且 stub 上游返回合法 Messages 响应
- **THEN** 客户端收到 OpenAI 兼容 `choices` 形态成功响应

