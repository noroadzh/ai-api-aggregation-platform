# web

控制台前端（**Vite + React + TypeScript**）。组件化约定见 [`docs/adr/0003-web-component-architecture.md`](../docs/adr/0003-web-component-architecture.md)。

## 目录

| 路径 | 用途 |
|---|---|
| `src/app/` | 路由与应用壳 |
| `src/pages/` | 薄页面（组装 feature） |
| `src/features/` | 功能切片（overview / channels / api-keys / usage） |
| `src/components/ui/` | 无业务 UI 原语 |
| `src/components/layout/` | AppShell 等布局 |
| `src/api/` | 共享 HTTP client |
| `src/types/` | 跨功能类型 |
| `src/styles/` | design tokens |
| `src/test/` | Vitest setup |
| `public/` | 静态资源 |

## 命令

```bash
npm install
npm run dev          # http://127.0.0.1:5173 ，代理 /healthz /v1 /api → :8080
npm run typecheck
npm test
npm run build
```

**写权限：** `.cursor/agents/frontend-react.md`。Go 服务在 `server/`，不要在此目录放服务端代码。
