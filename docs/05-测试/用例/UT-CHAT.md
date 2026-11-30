# UT-CHAT — Chat 应用层

### UT-CHAT-01 Complete 成功计量

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `application/chat/service_test.go` → `TestCompleteSuccessEmitsUsage` |
| 期望 | 成功响应写入 usage，status=success |

### UT-CHAT-02 失败通知 Observer

| 项 | 内容 |
|---|---|
| 优先级 | P1 |
| 自动化 | `TestCompleteFailureNotifiesObserver` |
| 期望 | 上游失败调用 ChannelFailed |

### UT-CHAT-03 流式计量口径（B-07）

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `TestStreamMetersEstimateWhenNoUsage` / `TestStreamMetersUpstreamUsage` |
| 期望 | 无上游 usage → `usage_source=estimate`；有 usage → `upstream` |
