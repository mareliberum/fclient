# ─── Stage 1: Build Go binary ────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /src

COPY go.mod ./
COPY . .
RUN go mod tidy

RUN go install github.com/swaggo/swag/cmd/swag@latest && \
    swag init -g cmd/server/main.go --output docs --parseDependency --parseInternal

RUN CGO_ENABLED=1 GOOS=linux go build -a -ldflags="-w -s" -o /out/server ./cmd/server

# ─── Stage 2: Runtime image ──────────────────────────────────────────────────
FROM alpine:3.19

RUN apk add --no-cache \
    nginx \
    openssl \
    sqlite \
    ca-certificates \
    tzdata \
    wget && \
    rm -rf /var/cache/apk/*

WORKDIR /app

COPY --from=builder /out/server /app/server

# Remove all default nginx configs and replace with ours
RUN rm -f /etc/nginx/http.d/*.conf /etc/nginx/conf.d/*.conf 2>/dev/null || true

COPY nginx/nginx.conf /etc/nginx/http.d/transport.conf
COPY nginx/generate-cert.sh /usr/local/bin/generate-cert.sh
COPY docker-entrypoint.sh /usr/local/bin/entrypoint.sh

RUN chmod +x /app/server /usr/local/bin/generate-cert.sh /usr/local/bin/entrypoint.sh && \
    mkdir -p /data /etc/nginx/ssl /var/log/nginx /var/lib/nginx/tmp

VOLUME ["/data", "/etc/nginx/ssl"]

EXPOSE 8888

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
