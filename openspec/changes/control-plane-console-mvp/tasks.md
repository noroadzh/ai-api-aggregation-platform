# Tasks

## 1. Server control plane

- [x] 1.1 domain/port + entity for session, control channel/alias/key/invoice
- [x] 1.2 infrastructure/controlstore memory + seed from config
- [x] 1.3 application/control services (auth, admin, tenant)
- [x] 1.4 httpserver routes `/api/admin/*` `/api/tenant/*` + tests
- [x] 1.5 wire cmd/gateway

## 2. Web

- [x] 2.1 api client session token; login against API
- [x] 2.2 features load from API (channels, models, keys, usage, billing)
- [x] 2.3 remove default mock-only path

## 3. Verify

- [x] 3.1 `go test ./...`
- [x] 3.2 `cd web && npm test && npm run typecheck`
