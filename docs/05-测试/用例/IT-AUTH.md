# IT-AUTH — 认证集成

### IT-AUTH-01 统一登录注册

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `tests/integration/auth_test.go` → `TestITAuthLoginRegister` |
| 期望 | 注册/登录返回 token；错误密码 401 |

### IT-AUTH-02 邮箱验证与 OIDC bypass

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `TestITEmailVerifyAndOIDCDev` |
| 期望 | pending 用户不可登录；verify 后可登录；OIDC code=dev 发会话 |
