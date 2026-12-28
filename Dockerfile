# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS go-build
WORKDIR /src
COPY backend-go/go.mod backend-go/go.sum ./
RUN go mod download
COPY backend-go/cmd ./cmd
COPY backend-go/internal ./internal
COPY backend-go/pkg ./pkg
# 容器使用 PostgreSQL；开发用 SQLite 需要另外打开 CGO。
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags='-s -w' -o /out/ ./cmd/server ./cmd/init-data

FROM node:24-alpine AS ui-build
WORKDIR /src
COPY adminx-ui/package*.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY adminx-ui/ ./
RUN npm run build
COPY deploy/precompress.mjs ./
RUN node precompress.mjs dist

FROM alpine:3.23 AS api
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -g 10001 adminx && adduser -D -u 10001 -G adminx adminx && \
    mkdir -p /app/media/uploads && chown -R 10001:10001 /app/media
WORKDIR /app
COPY --from=go-build /out/ /usr/local/bin/
COPY deploy/config.yaml ./configs/config.yaml
USER 10001:10001
EXPOSE 8000
STOPSIGNAL SIGTERM
HEALTHCHECK --interval=15s --timeout=5s --start-period=30s --retries=3 \
  CMD wget -T 4 -qO- http://127.0.0.1:8000/adminx/api/v1/common/health/ | grep -q '"db":"up"' || exit 1
CMD ["server"]

FROM nginx:1.30-alpine AS web
COPY deploy/nginx.conf /etc/nginx/nginx.conf
COPY --from=ui-build /src/dist/ /usr/share/nginx/html/adminx/
USER 101:101
EXPOSE 8080
STOPSIGNAL SIGQUIT
HEALTHCHECK --interval=15s --timeout=5s --retries=3 \
  CMD wget -T 4 -qO /dev/null http://127.0.0.1:8080/adminx/index.html || exit 1
ENTRYPOINT ["nginx"]
CMD ["-g", "daemon off;"]
