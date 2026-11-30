# UT-SECRETS — 渠道密钥箱

### UT-SECRETS-01 加解密往返

| 项 | 内容 |
|---|---|
| 优先级 | P0 |
| 自动化 | `secrets/box_test.go` → `TestBoxRoundTrip` |
| 期望 | Seal/Open 得到原文 |
