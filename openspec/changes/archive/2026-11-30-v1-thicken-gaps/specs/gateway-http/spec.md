## ADDED Requirements

### Requirement: Image edits and audio speech endpoints

系统 SHALL 提供 OpenAI 兼容的 `POST /v1/images/edits` 与 `POST /v1/audio/speech`，在配置了可用 OpenAI 类渠道时转发上游；鉴权与错误映射与现有 embeddings/images 一致。

#### Scenario: Speech requires auth

- **WHEN** 未带 API Key 调用 `POST /v1/audio/speech`
- **THEN** 返回 HTTP 401 `invalid_api_key`
