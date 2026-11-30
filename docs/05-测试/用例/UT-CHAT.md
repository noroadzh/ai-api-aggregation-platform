# UT-CHAT — Chat 与计量

### UT-CHAT-01 Stub 上游成功计量

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `chat/service_test.go` → `TestCompleteSuccessEmitsUsage` |
| 期望 | Complete 成功并向 Meter Emit success 记录 |

### UT-CHAT-02 失败触发 Observer

| 项 | 内容 |
|---|---|
| 优先级 | P1 |
| 自动化 | `TestCompleteFailureNotifiesObserver` |
| 期望 | 上游失败时 ChannelFailed 被调用 |
