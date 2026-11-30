# ADR 0003 — 前端组件化开发模式

| 项 | 内容 |
|---|---|
| 状态 | Accepted |
| 日期 | 2026-11-30 |

## 背景

控制台需长期承载渠道、Key、用量、账单等模块。散落页面脚本会导致复用差、边界不清。需在 `web/` 确立组件化与按功能切片的结构。

## 决策

技术栈：**Vite + React + TypeScript**。源码按以下约定组织：

| 目录 | 职责 |
|---|---|
| `src/app/` | 应用壳：路由、Provider、全局布局挂载 |
| `src/pages/` | 路由页面（薄）：组装 feature，少含业务细节 |
| `src/features/<name>/` | 功能切片：该域的 components / hooks / api / types |
| `src/components/ui/` | 可选薄封装；默认组件库见 [ADR 0005](./0005-antd-console-ui.md)（Ant Design） |
| `src/components/layout/` | 布局组件（AppShell、PageHeader、Nav） |
| `src/api/` | 跨功能 HTTP client 与错误映射 |
| `src/hooks/` | 跨功能 hooks |
| `src/types/` | 跨功能类型 |
| `src/styles/` | 设计 token 与全局样式 |
| `src/test/` | 测试 setup 与工具 |

规则：

1. **页面薄、功能厚**：业务 UI 优先放 `features/*`，不要堆在 `pages`。
2. **共享组件无业务**：`components/ui` 不依赖具体 feature / API。
3. **功能内聚**：同一 feature 的组件可互相引用；跨 feature 经 `components` 或提升共享。
4. **路径别名** `@/` → `src/`。
5. 控制台以操作效率为先；视觉遵循仓库前端约束，不用营销落地页套路。

## 后果

- 新页面：加 `pages` 路由 + 对应 `features` 切片
- `frontend-react` 代理按本结构落代码
- 详设前端章节与本 ADR 对齐

## 否决

- 仅 `pages/` + 巨型组件：难复用
- ~~过早上大型 UI 框架强绑定~~ → **已修订**：控制台采用 Ant Design（[ADR 0005](./0005-antd-console-ui.md)）；本 ADR 仍约束目录切片
