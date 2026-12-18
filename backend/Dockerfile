# ---- 构建阶段 ----
# 基础镜像统一走国内镜像源 docker.m.daocloud.io
FROM docker.m.daocloud.io/library/golang:1.26-alpine AS builder
WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bugserver ./cmd/server

# ---- 运行阶段 ----
FROM docker.m.daocloud.io/library/alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone
WORKDIR /app
COPY --from=builder /bugserver .
RUN mkdir -p /data/uploads
EXPOSE 8080
USER nobody
ENTRYPOINT ["/app/bugserver"]
