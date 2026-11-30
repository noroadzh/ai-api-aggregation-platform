## Context

承接「可售 V1 后加厚」清单：价目持久化、R-05/U-05、部门子账号、证书告警、多模态 edits/speech。

## Goals / Non-Goals

**Goals**：上述五项达到可验收 Scenario；有 DSN 时价目重启不丢；运营可改 routing.strategy。

**Non-Goals**：语义缓存、完整部门树 UI 权限矩阵、mTLS 全链路、非 OpenAI 兼容的 edits/speech 各厂方言。

## Decisions

1. **价目持久化**：表 `price_book_items`（book_id, model_alias, …）；启动 Load 覆盖 YAML 种子（DB 优先）；无 DSN 仍内存。
2. **路由可观测**：`GET/PUT /api/admin/routing` 暴露 strategy；Health 记录成功延迟 EWMA，hybrid/stability 使用之；控制台 Overview 或独立小设置。
3. **部门**：`departments` 表 + User.DepartmentID + Project.DepartmentID；会话带 department_id 时 ListProjects/Keys 过滤。
4. **证书**：配置 `tls.cert_file`（可多文件后续扩展为列表）；解析 PEM NotAfter；启动+12h ticker 告警。
5. **多模态**：复用 openai adapter HTTP 代理模式，与现有 images/transcriptions 一致。

## Risks

- DB 价目与 YAML 冲突：约定「有 PG 行则以 DB 为准」
- 部门过滤过严导致空列表：无 department 的用户保持租户级全量

## Migration

- `010_price_book_dept_cert.sql`
