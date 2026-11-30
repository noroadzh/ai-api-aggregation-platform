# UT-FX — 汇兑批价

### UT-FX-01 USD→CNY 绑定 rate id

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `server/internal/domain/policy/fx_test.go`、`chat/service_test.go` TestCompleteAppliesFX |
| 期望 | 价目 USD、记账 CNY 时 sell 换算且 `fx_rate_id` 非空 |

### UT-FX-02 同币种不写 fx

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `policy/fx_test.go` TestConvertMicroSameCurrency |
| 期望 | 同币种透传，`fx_rate_id` 为空 |
