# Proposal: user-console-auth

## Why

控制台仍是「选角色进入」，缺少 NewAPI 式统一登录、注册与用户数据管理，无法作为可售卖控制台演示。

## What Changes

- 统一 `users`（admin|user）与 `/api/auth/*`
- 可配置 `auth.allow_register`
- Admin 用户管理 CRUD（列表/创建/启停/调余额）
- 前端：账号密码登录/注册、个人中心、用户管理页；导航按角色

## Non-goals

充值码、OIDC、邮箱验证、PG 用户持久化
