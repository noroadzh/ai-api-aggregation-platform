## ADDED Requirements

### Requirement: Optional non-stream response cache

当 `cache.ttl_seconds` > 0 时，系统 SHALL 对非流式 Chat 按租户+模型+messages 指纹缓存成功响应；命中时返回缓存体并设置 `X-Cache: HIT`，未命中设置 `X-Cache: MISS`（在写入缓存后）。流式请求 MUST NOT 使用该缓存。

#### Scenario: Cache hit

- **WHEN** 相同租户与相同 Chat 请求体在 TTL 内再次非流式调用
- **THEN** 响应头含 `X-Cache: HIT` 且不重复依赖上游完成（允许跳过上游）
