# Design: user-console-auth

见 `docs/02-需求与设计/统一用户登录与用户管理.md`。

角色：`admin` 对应原运营面；`user` 对应原租户面。会话仍 Bearer token。密码 bcrypt。内存 `userstore`。
