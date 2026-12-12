FROM node:22-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
# Vite 的本機埠號工具會讀取集中預設值。
COPY backend/localport/default.txt /src/backend/localport/default.txt
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/flowerp .

# 使用 Alpine 的 shell／wget 提供可調 APP_PORT 的健康檢查。
FROM alpine:3.23
RUN addgroup -S -g 10001 flowerp && adduser -S -D -H -u 10001 -G flowerp flowerp
WORKDIR /app/backend
COPY --from=backend /out/flowerp /usr/local/bin/flowerp
COPY --from=frontend /src/frontend/dist /app/frontend/dist
ENV APP_ENV=production APP_DEBUG=false APP_PORT=8120
USER 10001:10001
EXPOSE 8120
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
  CMD wget -q -O /dev/null "http://127.0.0.1:${APP_PORT:-8120}/up" || exit 1
ENTRYPOINT ["flowerp"]
CMD ["serve", "--host", "0.0.0.0"]
