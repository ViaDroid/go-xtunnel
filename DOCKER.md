# Docker 部署指南

## 🐳 Docker 环境说明

go-xtunnel 提供了完整的Docker部署方案，包括：

- **隧道服务器**: 核心的端口转发服务
- **MySQL**: 用于测试数据库连接的示例服务
- **Redis**: 用于测试缓存连接的示例服务  
- **RabbitMQ**: 用于测试消息队列连接的示例服务
- **Nginx**: 反向代理和负载均衡

## 📁 Docker 文件结构

```
docker/
├── mysql/
│   └── init.sql           # MySQL初始化脚本
├── redis/
│   └── redis.conf         # Redis配置文件
└── nginx/
    └── nginx.conf         # Nginx配置文件

Dockerfile                 # 主应用Dockerfile
docker-compose.yml         # 开发环境配置
docker-compose.prod.yml    # 生产环境配置
docker-setup.sh           # 一键部署脚本
.dockerignore             # Docker忽略文件
```

## 🚀 快速开始

### 1. 环境准备

确保已安装Docker和Docker Compose:

```bash
# 检查Docker版本
docker --version
docker-compose --version
```

### 2. 一键部署

```bash
# 方式1: 使用脚本
./docker-setup.sh

# 方式2: 使用Makefile
make docker-setup

# 方式3: 手动执行
docker-compose build --no-cache
docker-compose up -d
```

### 3. 验证部署

```bash
# 检查服务状态
docker-compose ps

# 检查隧道服务器
curl http://localhost:8080/health

# 检查服务器状态API
curl http://localhost:8080/api/status
```

## 🔧 配置说明

### Dockerfile 多阶段构建

```dockerfile
# Stage 1: 构建阶段
FROM golang:1.22.1-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o xtunnel main.go

# Stage 2: 运行阶段  
FROM alpine:3.18
RUN apk --no-cache add ca-certificates tzdata
COPY --from=builder /app/xtunnel .
EXPOSE 8080
CMD ["./xtunnel", "server"]
```

### 服务端口映射

| 服务 | 容器端口 | 主机端口 | 说明 |
|------|----------|----------|------|
| 隧道服务器 | 8080 | 8080 | HTTP/WebSocket服务 |
| MySQL | 3306 | 3306 | 数据库服务 |
| Redis | 6379 | 6379 | 缓存服务 |
| RabbitMQ AMQP | 5672 | 5672 | 消息队列 |
| RabbitMQ Management | 15672 | 15672 | 管理界面 |
| Nginx | 80/443 | 80/443 | 反向代理 |

### 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| LOG_LEVEL | info | 日志级别 |
| TZ | Asia/Shanghai | 时区设置 |

## 💾 数据持久化

### 数据卷配置

```yaml
volumes:
  mysql_data:        # MySQL数据
  redis_data:        # Redis数据  
  rabbitmq_data:     # RabbitMQ数据
  logs:              # 应用日志
```

### 挂载目录

```yaml
volumes:
  - ./config.yaml:/home/appuser/config.yaml:ro  # 配置文件
  - ./logs:/home/appuser/logs                    # 日志目录
  - /etc/localtime:/etc/localtime:ro            # 时区同步
```

## 🌐 网络配置

### 自定义网络

```yaml
networks:
  xtunnel-network:
    driver: bridge
    ipam:
      config:
        - subnet: 172.20.0.0/16
```

### 服务发现

容器间可以通过服务名互相访问：

```bash
# 在客户端连接容器内服务
./xtunnel client --remote-host mysql --remote-port 3306
./xtunnel client --remote-host redis --remote-port 6379
./xtunnel client --remote-host rabbitmq --remote-port 5672
```

## 📊 监控和日志

### 健康检查

```yaml
healthcheck:
  test: ["CMD", "wget", "--spider", "http://localhost:8080/health"]
  interval: 30s
  timeout: 10s
  retries: 3
```

### 日志查看

```bash
# 查看所有服务日志
docker-compose logs -f

# 查看特定服务日志
docker-compose logs -f xtunnel-server
docker-compose logs -f mysql
docker-compose logs -f redis

# 查看实时日志
docker logs -f xtunnel-server
```

### 资源限制

生产环境配置了资源限制：

```yaml
deploy:
  resources:
    limits:
      cpus: '1.0'
      memory: 512M
    reservations:
      cpus: '0.25'  
      memory: 128M
```

## 🔐 安全配置

### 用户权限

```dockerfile
# 创建非root用户
RUN addgroup -g 1001 appuser && \
    adduser -D -u 1001 -G appuser appuser
USER appuser
```

### 数据库凭据

默认凭据 (生产环境请修改):

```yaml
# MySQL
MYSQL_ROOT_PASSWORD: rootpassword
MYSQL_USER: testuser  
MYSQL_PASSWORD: testpassword

# RabbitMQ
RABBITMQ_DEFAULT_USER: admin
RABBITMQ_DEFAULT_PASS: admin123
```

## 🚀 生产环境部署

### 1. 使用生产配置

```bash
# 启动生产环境
docker-compose -f docker-compose.prod.yml up -d

# 查看状态
docker-compose -f docker-compose.prod.yml ps
```

### 2. 反向代理配置

生产环境包含Nginx反向代理：

```nginx
upstream xtunnel_backend {
    server xtunnel-server:8080;
}

server {
    listen 80;
    location /tunnel {
        proxy_pass http://xtunnel_backend;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }
}
```

### 3. SSL/TLS 配置

```bash
# 生成SSL证书 (开发环境)
mkdir -p docker/nginx/ssl
openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout docker/nginx/ssl/server.key \
  -out docker/nginx/ssl/server.crt
```

## 🛠️ 故障排查

### 常见问题

1. **容器启动失败**
```bash
# 查看容器状态
docker-compose ps

# 查看错误日志  
docker-compose logs xtunnel-server
```

2. **端口冲突**
```bash
# 检查端口占用
lsof -i :8080
netstat -tlnp | grep 8080

# 修改端口映射
ports:
  - "8081:8080"  # 改为8081端口
```

3. **网络连接问题**
```bash
# 检查网络
docker network ls
docker network inspect go-xtunnel_xtunnel-network

# 测试服务连通性
docker-compose exec xtunnel-server ping mysql
```

4. **权限问题**
```bash
# 检查文件权限
ls -la config.yaml logs/

# 修复权限
sudo chown -R $USER:$USER logs/
```

### 调试命令

```bash
# 进入容器调试
docker-compose exec xtunnel-server sh
docker-compose exec mysql mysql -uroot -p

# 查看容器资源使用
docker stats

# 重建服务
docker-compose build --no-cache xtunnel-server
docker-compose up -d xtunnel-server
```

## 🧹 维护和清理

### 日常维护

```bash
# 查看磁盘使用
docker system df

# 清理未使用的镜像
docker image prune -f

# 清理未使用的容器
docker container prune -f

# 清理未使用的卷
docker volume prune -f
```

### 完全清理

```bash
# 停止并删除所有服务
make docker-clean

# 或手动清理
docker-compose down -v
docker system prune -a -f
```

### 备份和恢复

```bash
# 备份数据卷
docker run --rm -v go-xtunnel_mysql_data:/data \
  -v $(pwd):/backup alpine tar czf /backup/mysql_backup.tar.gz -C /data .

# 恢复数据卷
docker run --rm -v go-xtunnel_mysql_data:/data \
  -v $(pwd):/backup alpine tar xzf /backup/mysql_backup.tar.gz -C /data
```

## 📈 性能优化

### 1. 资源配置

```yaml
# 调整JVM参数 (如果使用Java)
environment:
  - JAVA_OPTS=-Xmx512m -Xms256m

# 调整Go程序参数
environment:  
  - GOMAXPROCS=2
  - GOMEMLIMIT=512MB
```

### 2. 网络优化

```yaml
# 使用host网络模式 (谨慎使用)
network_mode: host

# 或优化bridge网络
networks:
  xtunnel-network:
    driver: bridge
    driver_opts:
      com.docker.network.driver.mtu: 1450
```

### 3. 存储优化

```yaml
# 使用tmpfs减少磁盘IO
tmpfs:
  - /tmp:noexec,nosuid,size=100m
```

这个Docker配置提供了一个完整的开发和生产环境，让您可以快速部署和测试go-xtunnel项目！🐳