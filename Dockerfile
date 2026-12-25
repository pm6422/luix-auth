# Stage 1: Build dual React SPAs (experience + console)
FROM node:22-alpine AS ui-builder
WORKDIR /ui
COPY web/package.json web/package-lock.json* ./
RUN npm ci || npm install
COPY web/ ./
RUN npm run build

# Stage 2: Build single static Go binary with embedded UI & migrations
FROM golang:1.27-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY migrations.go static.go ./
COPY cmd/ ./cmd/
COPY db/ ./db/
COPY internal/ ./internal/
COPY web/dist/.gitkeep ./web/dist/.gitkeep
COPY --from=ui-builder /ui/dist/experience ./web/dist/experience
COPY --from=ui-builder /ui/dist/console ./web/dist/console
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/luix-passport ./cmd/passport

# Stage 3: Minimal non-root runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S passport && adduser -S -G passport passport
WORKDIR /app

COPY --from=go-builder /out/luix-passport /app/luix-passport
USER passport

ENV APP_ENV=prod \
    PORT=3011 \
    ADMIN_PORT=3012 \
    TZ=UTC \
    GOMEMLIMIT=64MiB

EXPOSE 3011 3012

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:3011/healthz || exit 1

ENTRYPOINT ["/app/luix-passport", "serve"]
