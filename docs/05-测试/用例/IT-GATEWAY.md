# IT-GATEWAY — 数据面 HTTP 集成

### IT-GATEWAY-01 Health 与 Models

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `tests/integration/gateway_test.go` → `TestITHealthAndModels` |
| 期望 | /healthz=200；带 Key 的 /v1/models 列出别名 |

### IT-GATEWAY-02 Chat Stub 成功

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `TestITChatCompletions` |
| 期望 | stub 上游返回 choices；无 Key 返回 401 |
