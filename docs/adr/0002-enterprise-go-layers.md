# ADR 0002 — Go 企业分层结构

| 项 | 内容 |
|---|---|
| 状态 | Accepted |
| 日期 | 2026-11-30 |

## 背景

首版 Gateway 代码按功能扁平包（`authn`/`router`/`adapter`/`gateway`）组织，不利于企业级扩展（计费、多租户、控制面）与依赖治理。

## 决策

`server/internal` 采用四层 + 组合根：

| 层 | 路径 | 职责 |
|---|---|---|
| 领域 | `internal/domain` | 实体、领域错误、**端口（接口）** |
| 应用 | `internal/application` | 用例编排（Chat、模型目录等） |
| 接口 | `internal/interfaces` | HTTP 接入、DTO、鉴权中间件 |
| 基础设施 | `internal/infrastructure` | 配置、鉴权实现、路由实现、上游 Provider、计量存储 |
| 组合根 | `cmd/gateway` | 组装依赖，禁止业务逻辑 |

依赖方向：`interfaces` → `application` → `domain` ← `infrastructure`（仅实现 domain/port）。

## 后果

- 上游调用仍只能经 Provider 端口实现（原 R-1，路径改为 `infrastructure/provider`）
- 单测可替换 port；HTTP 层变薄
- 详设包结构需与本 ADR 对齐

## 否决

- 继续扁平 `internal/<feature>`：短期快，长期循环依赖与用例膨胀
- 过度微服务拆仓：当前单仓数据面足够
