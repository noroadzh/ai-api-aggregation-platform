# Multi-stage: build web + gateway, serve console from same process.
FROM node:22-alpine AS webbuild
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27-bookworm AS gobuild
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -o /out/gateway ./cmd/gateway

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl \
  && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=gobuild /out/gateway /app/gateway
COPY server/migrations /app/migrations
COPY server/configs/gateway.compose.yaml /app/configs/gateway.yaml
COPY --from=webbuild /web/dist /app/web/dist
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=5 CMD curl -fsS http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/gateway"]
CMD ["-config", "/app/configs/gateway.yaml", "-migrations", "/app/migrations", "-web", "/app/web/dist"]
