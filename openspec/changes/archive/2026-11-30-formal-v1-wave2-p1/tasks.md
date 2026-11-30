## 1. 渠道分组与能力（U-03 / U-01）

- [x] 1.1 Channel.Group / Capabilities 贯通 API 与 config_json
- [x] 1.2 路由同优先级 GroupRank
- [x] 1.3 控制台分组/标签/筛选
- [x] 1.4 用例 TestGroupPreferredWithinPriority

## 2. 价目与账单

- [x] 2.1 价目 PUT / items upsert/delete + Chat 价目同步
- [x] 2.2 控制台 `/pricing`
- [x] 2.3 invoice lines API + BillingList 展开

## 3. 项目子账号（F-04）

- [x] 3.1 User/Session project_id + 迁移
- [x] 3.2 Keys/Usage/CreateKey 作用域
- [x] 3.3 用户管理可绑项目

## 4. 排队与缓存（R-07 / E-02）

- [x] 4.1 WaitConcurrency + 配置
- [x] 4.2 ResponseCache + X-Cache
- [x] 4.3 令牌预算 Progress

## 5. 验收

- [x] 5.1 `go test ./...`
- [x] 5.2 `web` build

## Retroactive

实现已在 Wave 2 完成；本 tasks 用于 OpenSpec 闭环与 archive。
