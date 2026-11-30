# FE-AUTH — 前端会话权限

### FE-AUTH-01 路由角色门禁

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `web/src/features/auth/session.test.ts` |
| 期望 | admin/user 对 channels、billing、wallet 等路径的访问符合角色矩阵 |

### FE-AUTH-02 登录页冒烟（Playwright）

| 项 | 内容 |
|---|---|
| 优先级 | P1 |
| 自动化 | `web/e2e/login.spec.ts`（`npm run test:e2e`） |
| 期望 | `/login` 展示品牌「聚合平台」、用户名/密码与登录按钮 |
