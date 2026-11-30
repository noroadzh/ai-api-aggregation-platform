# UT-USERSTORE — 用户与会话

### UT-USERSTORE-01 注册登录与会话

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `userstore/memory_test.go` → `TestRegisterLoginSession` |
| 期望 | 注册后可登录；错误密码失败；IssueSession 可查 |

### UT-USERSTORE-02 充值与调账

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `TestCreditAndAdjust` |
| 期望 | CreditUser / AdjustBalance 正确变更 balance_micro |

### UT-USERSTORE-03 邮箱验证门禁

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `TestEmailVerifyGate` |
| 期望 | require_email_verify 时注册为 pending；VerifyEmail 后可登录 |
