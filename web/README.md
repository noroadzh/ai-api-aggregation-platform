# web

控制台前端（**Vite + React + TypeScript**）。组件化约定见 [`docs/adr/0003-web-component-architecture.md`](../docs/adr/0003-web-component-architecture.md)；M2 页面设计见 [`docs/02-需求与设计/前端控制台-M2页面设计.md`](../docs/02-需求与设计/前端控制台-M2页面设计.md)。

## 目录

| 路径 | 用途 |
|---|---|
| `src/app/` | 路由与应用壳 |
| `src/pages/` | 薄页面（组装 feature） |
| `src/features/` | auth / overview / channels / models / api-keys / usage / billing |
| `src/components/ui/` | 无业务 UI 原语 |
| `src/components/layout/` | AppShell |
| `src/mocks/` | 本地 mock 数据（未接控制面） |
| `src/api/` | 共享 HTTP client（健康检查等） |
| `src/types/` | 跨功能类型 |
| `src/styles/` | design tokens |
| `src/test/` | Vitest setup |

## 本地预览

```bash
npm install
npm run dev          # http://127.0.0.1:5173
# 打开后选「平台运营」或「租户用户」进入对应导航
# 代理：/healthz /v1 /api → :8080
npm run typecheck
npm test
npm run build
```

Mock 会话存在 `sessionStorage`（键 `aigw.mock.session`）。退出或清存储可重新选角色。

**写权限：** `.cursor/agents/frontend-react.md`。Go 服务在 `server/`。
