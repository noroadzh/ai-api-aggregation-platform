## ADDED Requirements

### Requirement: Overload wait queue

当配置了 `rate_limit.queue_timeout_ms` > 0 时，Key 并发槽位占满后，系统 SHALL 在超时时间内等待可用槽位（等待者数量受 `queue_size` 限制）；超时仍无槽位则按既有过载策略拒绝或降级模型。

#### Scenario: Queued acquire succeeds

- **WHEN** 并发上限为 1 且已有一请求占槽，另一同 Key 请求在排队窗口内等待，前一请求释放
- **THEN** 排队中的请求获得槽位并继续处理

#### Scenario: Queue timeout

- **WHEN** 槽位在 `queue_timeout_ms` 内未释放
- **THEN** 等待失败，调用方按既有并发失败路径处理（429 或 fallback_model）
