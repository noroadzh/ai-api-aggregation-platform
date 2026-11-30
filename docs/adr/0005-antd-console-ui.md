# ADR 0005 — 控制台采用 Ant Design

| 项 | 内容 |
|---|---|
| 状态 | Accepted |
| 日期 | 2026-11-30 |
| 关联 | 修订 ADR 0003「过早上大型 UI 框架」否决项 |

## 背景

控制台表单控件（尤其日期时间）、表格与反馈态需要与常见企业后台体验对齐。用户明确选择引入 **Ant Design**。

## 决策

1. `web/` 控制台以 **Ant Design 5.x** 为默认组件库；日期用 antd `DatePicker`（底层 **dayjs**，不用 Moment.js）。
2. 入口用 `ConfigProvider` + `zh_CN` 语言包；主题色贴近现有青绿 token（`colorPrimary: #0f766e`）。
3. **保留** ADR 0003 目录切片（`pages` 薄 / `features` 厚）；`components/ui` 降级为可选薄封装，新代码优先直接使用 `antd`。
4. 迁移策略：壳 + 登录 + 令牌等核心页先迁；其余 feature 同批替换列表/表单/弹窗。

## 后果

- 依赖增加：`antd`、`@ant-design/icons`（按需）、`dayjs`（antd peer）。
- M2 设计文档「自研 UI 原语」改为「Ant Design + feature 切片」。
- 单测中依赖自研 Button 的用例改为 antd 或保留兼容封装。

## 否决

- Moment.js：过时；antd 5 已用 dayjs。
- 同时引入多套 UI 库。
