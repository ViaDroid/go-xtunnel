# go-xtunnel Makefile

.PHONY: build clean test run-server run-client install help

# 默认目标
all: build

# 编译项目
build:
	@echo "🔨 Building go-xtunnel..."
	go build -o xtunnel main.go
	@echo "✅ Build complete: ./xtunnel"

# 清理构建产物
clean:
	@echo "🧹 Cleaning..."
	rm -f xtunnel
	go clean

# 运行测试
test:
	@echo "🧪 Running tests..."
	go test ./...

# 初始化依赖
deps:
	@echo "📦 Installing dependencies..."
	go mod tidy
	go mod download

# 启动服务器 (开发模式)
run-server:
	@echo "🚀 Starting server..."
	./xtunnel server --port 8080 --host 0.0.0.0 --log-level debug

# 启动客户端 (MySQL示例)
run-client-mysql:
	@echo "🔗 Starting MySQL tunnel client..."
	./xtunnel client --server ws://localhost:8080/tunnel --local-port 3306 --remote-host localhost --remote-port 3306 --log-level debug

# 启动客户端 (RabbitMQ示例)  
run-client-mq:
	@echo "🔗 Starting RabbitMQ tunnel client..."
	./xtunnel client --server ws://localhost:8080/tunnel --local-port 5672 --remote-host localhost --remote-port 5672 --log-level debug

# 启动客户端 (Redis示例)
run-client-redis:
	@echo "🔗 Starting Redis tunnel client..."
	./xtunnel client --server ws://localhost:8080/tunnel --local-port 6379 --remote-host localhost --remote-port 6379 --log-level debug

# 使用配置文件启动服务器
run-server-config:
	@echo "🚀 Starting server with config..."
	./xtunnel server --config config.yaml

# 使用配置文件启动客户端
run-client-config:
	@echo "🔗 Starting client with config..."
	./xtunnel client --config config.yaml

# 安装到系统
install: build
	@echo "📥 Installing to /usr/local/bin..."
	sudo cp xtunnel /usr/local/bin/
	@echo "✅ Installed successfully"

# 交叉编译
build-all:
	@echo "🔨 Cross-compiling for multiple platforms..."
	GOOS=linux GOARCH=amd64 go build -o dist/xtunnel-linux-amd64 main.go
	GOOS=windows GOARCH=amd64 go build -o dist/xtunnel-windows-amd64.exe main.go
	GOOS=darwin GOARCH=amd64 go build -o dist/xtunnel-darwin-amd64 main.go
	GOOS=darwin GOARCH=arm64 go build -o dist/xtunnel-darwin-arm64 main.go
	@echo "✅ Cross-compilation complete: ./dist/"

# 创建发布包
release: build-all
	@echo "📦 Creating release packages..."
	mkdir -p dist
	cd dist && \
	tar -czf xtunnel-linux-amd64.tar.gz xtunnel-linux-amd64 && \
	tar -czf xtunnel-darwin-amd64.tar.gz xtunnel-darwin-amd64 && \
	tar -czf xtunnel-darwin-arm64.tar.gz xtunnel-darwin-arm64 && \
	zip xtunnel-windows-amd64.zip xtunnel-windows-amd64.exe
	@echo "✅ Release packages created in ./dist/"

# 运行演示
demo: build
	@echo "🎬 Running demo..."
	./test.sh

# 代码格式化
fmt:
	@echo "🎨 Formatting code..."
	go fmt ./...

# 代码检查
lint:
	@echo "🔍 Running linter..."
	golangci-lint run

# 生成文档
docs:
	@echo "📚 Generating documentation..."
	godoc -http=:6060 &
	@echo "📖 Documentation server started at http://localhost:6060"

# Docker 命令
docker-build:
	@echo "🐳 Building Docker image..."
	docker build -t go-xtunnel:latest .

docker-run:
	@echo "🐳 Running Docker container..."
	docker run -d --name xtunnel-server -p 8080:8080 go-xtunnel:latest

docker-stop:
	@echo "🐳 Stopping Docker container..."
	docker stop xtunnel-server || true
	docker rm xtunnel-server || true

docker-logs:
	@echo "🐳 Showing Docker logs..."
	docker logs -f xtunnel-server

# Docker Compose 命令
compose-up:
	@echo "🐳 Starting Docker Compose services..."
	docker-compose up -d

compose-down:
	@echo "🐳 Stopping Docker Compose services..."
	docker-compose down

compose-logs:
	@echo "🐳 Showing Docker Compose logs..."
	docker-compose logs -f

compose-restart:
	@echo "🐳 Restarting Docker Compose services..."
	docker-compose restart

compose-build:
	@echo "🐳 Building Docker Compose services..."
	docker-compose build --no-cache

# 完整的Docker环境设置
docker-setup: compose-build compose-up
	@echo "🎉 Docker environment is ready!"
	@echo "Server: http://localhost:8080"
	@echo "MySQL: localhost:3306 (testuser/testpassword)"
	@echo "Redis: localhost:6379"
	@echo "RabbitMQ: localhost:15672 (admin/admin123)"

# 清理Docker资源
docker-clean:
	@echo "🧹 Cleaning Docker resources..."
	docker-compose down -v
	docker system prune -f
	docker volume prune -f

# 帮助信息
help:
	@echo "go-xtunnel Makefile Commands:"
	@echo ""
	@echo "🔨 Build Commands:"
	@echo "  build         - Build the project"
	@echo "  build-all     - Cross-compile for multiple platforms"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Install dependencies"
	@echo ""
	@echo "🚀 Run Commands:"
	@echo "  run-server           - Start server (debug mode)"
	@echo "  run-client-mysql     - Start MySQL tunnel client"
	@echo "  run-client-mq        - Start RabbitMQ tunnel client"
	@echo "  run-client-redis     - Start Redis tunnel client"
	@echo "  run-server-config    - Start server with config file"
	@echo "  run-client-config    - Start client with config file"
	@echo ""
	@echo "🐳 Docker Commands:"
	@echo "  docker-build         - Build Docker image"
	@echo "  docker-run           - Run Docker container"
	@echo "  docker-stop          - Stop Docker container"
	@echo "  docker-logs          - Show Docker logs"
	@echo "  compose-up           - Start Docker Compose services"
	@echo "  compose-down         - Stop Docker Compose services"
	@echo "  compose-logs         - Show Docker Compose logs"
	@echo "  compose-restart      - Restart Docker Compose services"
	@echo "  compose-build        - Build Docker Compose services"
	@echo "  docker-setup         - Complete Docker environment setup"
	@echo "  docker-clean         - Clean Docker resources"
	@echo ""
	@echo "🧪 Development Commands:"
	@echo "  test          - Run tests"
	@echo "  fmt           - Format code"
	@echo "  lint          - Run linter"
	@echo "  demo          - Run demonstration"
	@echo ""
	@echo "📦 Release Commands:"
	@echo "  install       - Install to system"
	@echo "  release       - Create release packages"
	@echo ""
	@echo "📚 Documentation:"
	@echo "  docs          - Start documentation server"
	@echo "  help          - Show this help message"