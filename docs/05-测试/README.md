# 05 — 测试文档

| 文档 | 说明 |
|---|---|
| [00-测试用例编写说明](./00-测试用例编写说明.md) | 分层、编号、模板、评审清单 |
| [用例目录](./用例目录.md) | 模块索引与覆盖矩阵 |
| [用例/](./用例/) | 各模块用例明细（UT/IT/FE） |

## 快速跑测

```bash
cd server && go test ./...
cd server && go test ./tests/integration/ -count=1
cd web && npm test -- --run
```
