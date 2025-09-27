# 多阶段构建 Dockerfile
# Stage 1: 构建阶段
FROM golang:1.22.1-alpine AS builder

# 设置工作目录
WORKDIR /app

# 安装必要的工具
RUN apk add --no-cache git ca-certificates

# 复制 go mod 文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o xtunnel main.go

# Stage 2: 运行阶段
FROM alpine:3.18

# 安装运行时依赖
RUN apk --no-cache add ca-certificates tzdata

# 设置时区
ENV TZ=Asia/Shanghai

# 创建非root用户
RUN addgroup -g 1001 appuser && \
    adduser -D -u 1001 -G appuser appuser

# 设置工作目录
WORKDIR /home/appuser

# 从构建阶段复制二进制文件
COPY --from=builder /app/xtunnel .
COPY --from=builder /app/config.yaml .

# 更改文件所有权
RUN chown -R appuser:appuser /home/appuser

# 切换到非root用户
USER appuser

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# 默认命令
CMD ["./xtunnel", "server", "--config", "config.yaml"]