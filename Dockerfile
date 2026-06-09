FROM golang:1.23-bookworm AS backend-builder

ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=sum.golang.google.cn

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/videoBackend ./main.go

FROM node:20-bookworm AS frontend-builder

WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm config set registry https://registry.npmmirror.com
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM debian:bookworm-slim AS backend

RUN sed -i 's|deb.debian.org|mirrors.aliyun.com|g' /etc/apt/sources.list.d/debian.sources \
    && sed -i 's|security.debian.org|mirrors.aliyun.com|g' /etc/apt/sources.list.d/debian.sources \
    && apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates netcat-openbsd \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=backend-builder /out/videoBackend /app/videoBackend
COPY docker/backend/entrypoint.sh /app/entrypoint.sh

RUN chmod +x /app/videoBackend /app/entrypoint.sh \
    && mkdir -p /app/config /app/storage/logs /app/storage/media /app/storage/image /app/storage/video

EXPOSE 8010
ENTRYPOINT ["/app/entrypoint.sh"]

FROM nginx:1.27-alpine AS frontend

COPY --from=frontend-builder /src/dist /usr/share/nginx/html
COPY docker/nginx/default.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
