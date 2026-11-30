# UT-WALLET — 钱包

### UT-WALLET-01 生成与兑换

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `wallet/store_test.go` → `TestCreateAndRedeem` |
| 期望 | 生成码可兑一次；重复兑换失败 |

### UT-WALLET-02 非法面额

| 项 | 内容 |
|---|---|
| 优先级 | P1 |
| 自动化 | `TestCreateInvalidAmount` |
| 期望 | amount_micro≤0 返回错误 |
