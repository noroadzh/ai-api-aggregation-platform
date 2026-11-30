# UT-AUTHN — API Key 鉴权

### UT-AUTHN-01 合法 Bearer 鉴权

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `server/internal/infrastructure/authn/store_test.go` → `TestAuthenticateBearer` |
| 步骤 | 使用配置中的明文 Key 构造 `Authorization: Bearer …` |
| 期望 | 返回对应 KeyID / TenantID；错误 Key 返回 `ErrInvalidAPIKey` |

### UT-AUTHN-02 吊销后不可用

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `store_test.go` → `TestRevoke` |
| 步骤 | Register 后 Revoke，再 AuthenticateBearer |
| 期望 | 返回 `ErrInvalidAPIKey` |
