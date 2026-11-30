# server

Go 服务程序根目录（AI Gateway、供应商适配、结算等）。

| 路径 | 用途 |
|---|---|
| `cmd/` | 进程入口 |
| `internal/` | 私有业务包（默认实现放这里） |
| `pkg/` | 可被外部引用的稳定库（慎用，优先 internal） |
| `configs/` | 服务配置样例 / 模板 |
| `scripts/` | 服务侧脚本 |

**写权限：** `.cursor/agents/golang-senior.md`（及任务明确授权的 `change-applier` / `impl-executor`，但仍应落在本目录）。

前端在仓库根下的 `web/`，不要在此目录放 React 工程。
