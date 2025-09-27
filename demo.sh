#!/bin/bash

# go-xtunnel 完整演示脚本
# 演示 MySQL 端口转发的完整流程

set -e

echo "🚀 go-xtunnel 端口转发演示"
echo "================================="
echo

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 检查依赖
check_dependencies() {
    echo -e "${BLUE}📋 检查依赖...${NC}"
    
    if ! command -v go &> /dev/null; then
        echo -e "${RED}❌ Go 未安装${NC}"
        exit 1
    fi
    
    if [ ! -f "./xtunnel" ]; then
        echo -e "${YELLOW}⚙️  编译 go-xtunnel...${NC}"
        go build -o xtunnel main.go
    fi
    
    echo -e "${GREEN}✅ 依赖检查完成${NC}"
    echo
}

# 启动服务器
start_server() {
    echo -e "${BLUE}🖥️  启动隧道服务器...${NC}"
    echo "服务器地址: 0.0.0.0:8080"
    echo "协议: HTTP/WebSocket"
    echo
    
    # 启动服务器（后台运行）
    nohup ./xtunnel server \
        --port 8080 \
        --host 0.0.0.0 \
        --log-level info > server.log 2>&1 &
    
    SERVER_PID=$!
    echo "服务器 PID: $SERVER_PID"
    
    # 等待服务器启动
    echo "⏳ 等待服务器启动..."
    sleep 2
    
    # 检查服务器状态
    if curl -s http://localhost:8080/health > /dev/null; then
        echo -e "${GREEN}✅ 服务器启动成功${NC}"
        
        # 显示服务器状态
        echo "📊 服务器状态:"
        curl -s http://localhost:8080/api/status | jq . 2>/dev/null || curl -s http://localhost:8080/api/status
        echo
    else
        echo -e "${RED}❌ 服务器启动失败${NC}"
        exit 1
    fi
}

# 演示客户端使用
demo_client() {
    echo -e "${BLUE}🔗 客户端使用演示${NC}"
    echo "================================="
    echo
    
    echo "1. MySQL 端口转发示例:"
    echo "   本地端口: 3306"
    echo "   远程目标: localhost:3306"
    echo
    echo "   命令: ./xtunnel client \\"
    echo "           --server ws://localhost:8080/tunnel \\"
    echo "           --local-port 3306 \\"
    echo "           --remote-host localhost \\"
    echo "           --remote-port 3306"
    echo
    
    echo "2. RabbitMQ 端口转发示例:"
    echo "   本地端口: 5672"
    echo "   远程目标: mq.example.com:5672"
    echo
    echo "   命令: ./xtunnel client \\"
    echo "           --server ws://localhost:8080/tunnel \\"
    echo "           --local-port 5672 \\"
    echo "           --remote-host mq.example.com \\"
    echo "           --remote-port 5672"
    echo
    
    echo "3. Redis 端口转发示例:"
    echo "   本地端口: 6379"
    echo "   远程目标: cache.example.com:6379"
    echo
    echo "   命令: ./xtunnel client \\"
    echo "           --server ws://localhost:8080/tunnel \\"
    echo "           --local-port 6379 \\"
    echo "           --remote-host cache.example.com \\"
    echo "           --remote-port 6379"
    echo
}

# 配置文件示例
show_config_example() {
    echo -e "${BLUE}📝 配置文件使用示例${NC}"
    echo "================================="
    echo
    
    echo "配置文件路径: ./config.yaml"
    echo
    echo "使用配置文件启动:"
    echo "  服务器: ./xtunnel server --config config.yaml"
    echo "  客户端: ./xtunnel client --config config.yaml"
    echo
    
    echo "配置文件内容预览:"
    echo "---"
    head -20 config.yaml
    echo "..."
    echo "---"
    echo
}

# 清理函数
cleanup() {
    echo
    echo -e "${YELLOW}🧹 清理资源...${NC}"
    
    # 停止服务器
    if [ ! -z "$SERVER_PID" ]; then
        kill $SERVER_PID 2>/dev/null || true
    fi
    
    # 清理所有相关进程
    pkill -f "xtunnel server" 2>/dev/null || true
    
    echo -e "${GREEN}✅ 清理完成${NC}"
}

# 主函数
main() {
    # 设置清理信号处理
    trap cleanup EXIT INT TERM
    
    # 执行演示步骤
    check_dependencies
    start_server
    demo_client
    show_config_example
    
    echo -e "${GREEN}🎉 演示完成！${NC}"
    echo
    echo "💡 使用提示:"
    echo "   1. 服务器正在后台运行，可以开始测试客户端连接"
    echo "   2. 按 Ctrl+C 停止演示并清理所有进程"
    echo "   3. 查看 server.log 了解服务器详细日志"
    echo "   4. 使用 make help 查看更多命令"
    echo
    
    # 保持脚本运行，等待用户中断
    echo "⏸️  按 Ctrl+C 停止演示..."
    while true; do
        sleep 1
    done
}

# 运行主函数
main