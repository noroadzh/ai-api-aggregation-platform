# OIDC / Keycloak 本地联调

Gateway 使用 OpenID discovery + **JWKS 校验 id_token**（`go-oidc`）。`allow_dev_bypass` 仅本地调试。

## 启动 Keycloak（Compose profile）

```bash
cd deploy
docker compose --profile oidc up -d keycloak
```

- Admin：`http://localhost:8081` → `admin` / `admin`
- Realm：`aigw`（导入自 `deploy/keycloak/realm-aigw.json`）
- Client：`aigw-console` / secret `aigw-console-secret-change-me`
- 演示用户：`oidc-demo` / `oidc-demo`

## Gateway 配置（本机跑 Gateway 时）

在 `gateway.local.yaml`：

```yaml
auth:
  oidc:
    issuer: "http://localhost:8081/realms/aigw"
    client_id: "aigw-console"
    client_secret: "aigw-console-secret-change-me"
    redirect_url: "http://localhost:8080/api/auth/oidc/callback"
    allow_dev_bypass: false
```

浏览器打开控制台登录页 →「OIDC 登录」→ Keycloak → 回调后拿到 session token。

## 容器内 Gateway 注意

若 Gateway 也在 Compose 网络内，浏览器看到的 issuer 仍是 `localhost:8081`，而容器内换票需能解析同一 issuer URL。推荐本机进程联调，或配置 Keycloak `KC_HOSTNAME` / 反向代理使内外一致。
