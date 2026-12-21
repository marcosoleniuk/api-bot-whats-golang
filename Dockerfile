# Imagem única (monolito): a API Go também serve o painel de administração,
# que é compilado como site estático (Next.js "output: export").
#
#   docker build -t whatsapp-bot .
#   docker run -d --name whatsapp-bot --restart unless-stopped --env-file .env \
#     -p 8080:8080 -v whatsapp-data:/app/data whatsapp-bot
#
# API em /api/v1/*, saúde em /health e painel em / — tudo na porta 8080.

# ---------------------------------------------------------------- Painel (Next.js -> estático)
FROM node:24-alpine AS web-builder
WORKDIR /web
RUN corepack enable
ENV NEXT_TELEMETRY_DISABLED=1
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

# ---------------------------------------------------------------- API (Go)
FROM golang:1.26-alpine AS api-builder

RUN apk add --no-cache gcc musl-dev sqlite-dev git

WORKDIR /src

COPY go.mod go.sum ./
COPY dependencies/go.mod dependencies/go.sum ./dependencies/
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
COPY dependencies ./dependencies

RUN CGO_ENABLED=1 GOOS=linux go build -mod=mod -a -installsuffix cgo \
    -ldflags="-w -s" \
    -o /out/whatsapp-bot \
    ./cmd/api/main.go

# ---------------------------------------------------------------- Runtime
FROM alpine:latest

RUN apk add --no-cache \
    ca-certificates \
    bash \
    sqlite-libs \
    tzdata \
    && update-ca-certificates

RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /app

COPY --from=api-builder /out/whatsapp-bot /app/whatsapp-bot
COPY --from=web-builder /web/out /app/web

RUN mkdir -p /app/data /app/storage/media && \
    chown -R appuser:appuser /app

ENV ADMIN_WEB_DIR=/app/web

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=10s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["/app/whatsapp-bot"]
