# server

Go 服务（企业分层）。详见 `docs/adr/0002-enterprise-go-layers.md`。

## 分层

```text
cmd/gateway                 组合根
internal/interfaces         HTTP 接入
internal/application        用例（chat / catalog …）
internal/domain             实体 / 端口 / 错误 / 策略
internal/infrastructure     配置、鉴权、路由、上游 Provider、计量
```

依赖：`interfaces → application → domain ← infrastructure`。

## 命令

```bash
export PATH="$HOME/.local/go/bin:$PATH"
cd server
go test ./...
go run ./cmd/gateway -config configs/gateway.example.yaml
```

**写权限：** `golang-senior`（仅 `server/**`）。
