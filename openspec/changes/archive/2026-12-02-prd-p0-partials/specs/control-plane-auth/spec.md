## ADDED Requirements

### Requirement: Console UI respects staff role granularity

控制台会话 MUST 保留服务端角色 `admin`、`operator`、`readonly`（以及租户 `user`），不得将运营细角色折叠为单一 `admin` 后再做导航授权。`readonly` MUST 可访问只读运营页且 MUST NOT 展示或启用突变操作；`operator` MUST 可执行既有 staffWrite 允许的运营写操作；`admin` 保持最高运营权限。服务端 RBAC 仍为权威，UI 裁剪不得削弱 API 校验。

#### Scenario: Readonly cannot mutate

- **WHEN** 用户以 `readonly` 登录控制台
- **THEN** 写操作入口 MUST 不可用（隐藏或禁用），且直接调用写 API 仍返回 403

#### Scenario: Operator keeps distinct role in session

- **WHEN** 用户以 `operator` 登录
- **THEN** 会话中的 role MUST 为 `operator`（不是被规范成 `admin`）
