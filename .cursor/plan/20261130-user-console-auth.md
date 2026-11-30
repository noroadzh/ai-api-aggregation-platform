# 统一用户登录与用户管理

Design: `docs/02-需求与设计/统一用户登录与用户管理.md`  
OpenSpec: `openspec/changes/user-console-auth/`

## 实现顺序

1. entity/conf/userstore
2. httpserver auth + admin users；会话角色 admin/user
3. 前端 Login 表单、Profile、Users；导航调整
4. 测试推送
