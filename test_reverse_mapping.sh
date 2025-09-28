#!/bin/bash

# go-xtunnel 反向端口映射功能测试脚本

echo "======================================="
echo "  go-xtunnel 反向端口映射功能测试"
echo "======================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 工作目录
WORKDIR="/Users/leo/development/goProjects/go-xtunnel"

# 测试配置
TEST_SERVER_PORT=3001
TEST_MAPPING_PORT=9999

# PID变量
TEST_SERVER_PID=""
TUNNEL_SERVER_PID=""
TUNNEL_CLIENT_PID=""

# 清理函数
cleanup() {
    echo -e "${YELLOW}正在清理进程...${NC}"
    
    if [ ! -z "$TEST_SERVER_PID" ]; then
        kill $TEST_SERVER_PID 2>/dev/null
        echo "已停止测试HTTP服务器 (PID: $TEST_SERVER_PID)"
    fi
    
    if [ ! -z "$TUNNEL_SERVER_PID" ]; then
        kill $TUNNEL_SERVER_PID 2>/dev/null
        echo "已停止隧道服务器 (PID: $TUNNEL_SERVER_PID)"
    fi
    
    if [ ! -z "$TUNNEL_CLIENT_PID" ]; then
        kill $TUNNEL_CLIENT_PID 2>/dev/null
        echo "已停止隧道客户端 (PID: $TUNNEL_CLIENT_PID)"
    fi
    
    # 确保端口释放
    pkill -f "python3.*$TEST_SERVER_PORT" 2>/dev/null
    pkill -f "xtunnel" 2>/dev/null
    
    echo -e "${GREEN}清理完成${NC}"
}

# 设置陷阱
trap cleanup EXIT
trap cleanup INT

# 检查依赖
check_dependencies() {
    echo -e "${BLUE}检查依赖...${NC}"
    
    if ! command -v python3 &> /dev/null; then
        echo -e "${RED}错误：需要 python3${NC}"
        exit 1
    fi
    
    if [ ! -f "$WORKDIR/xtunnel" ]; then
        echo -e "${RED}错误：xtunnel 可执行文件不存在，请先编译${NC}"
        exit 1
    fi
    
    echo -e "${GREEN}依赖检查通过${NC}"
}

# 创建测试HTTP服务器
create_test_server() {
    echo -e "${BLUE}创建测试HTTP服务器...${NC}"
    
    cat > "$WORKDIR/test_server.py" << EOF
#!/usr/bin/env python3
import http.server
import socketserver
import sys

class TestHandler(http.server.SimpleHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.send_header('Content-type', 'text/plain; charset=utf-8')
        self.end_headers()
        response = f'Hello from client local service on port $TEST_SERVER_PORT!\\n'
        response += f'Request path: {self.path}\\n'
        response += f'Time: $(date)\\n'
        self.wfile.write(response.encode('utf-8'))

    def log_message(self, format, *args):
        print(f"[Test Server] {format % args}")

try:
    PORT = $TEST_SERVER_PORT
    with socketserver.TCPServer(("", PORT), TestHandler) as httpd:
        print(f"[Test Server] Starting HTTP server on port {PORT}")
        httpd.serve_forever()
except Exception as e:
    print(f"[Test Server] Error: {e}")
    sys.exit(1)
EOF

    chmod +x "$WORKDIR/test_server.py"
}

# 启动测试HTTP服务器
start_test_server() {
    echo -e "${BLUE}启动测试HTTP服务器 (端口 $TEST_SERVER_PORT)...${NC}"
    
    cd "$WORKDIR"
    python3 test_server.py &
    TEST_SERVER_PID=$!
    
    sleep 2
    
    # 验证服务器启动
    if curl -s "http://localhost:$TEST_SERVER_PORT" > /dev/null; then
        echo -e "${GREEN}测试HTTP服务器启动成功 (PID: $TEST_SERVER_PID)${NC}"
    else
        echo -e "${RED}测试HTTP服务器启动失败${NC}"
        exit 1
    fi
}

# 启动隧道服务器
start_tunnel_server() {
    echo -e "${BLUE}启动隧道服务器...${NC}"
    
    cd "$WORKDIR"
    ./xtunnel server --config test_port_mapping.yaml > server.log 2>&1 &
    TUNNEL_SERVER_PID=$!
    
    sleep 3
    
    # 验证服务器启动
    if curl -s "http://localhost:8080/health" > /dev/null; then
        echo -e "${GREEN}隧道服务器启动成功 (PID: $TUNNEL_SERVER_PID)${NC}"
    else
        echo -e "${RED}隧道服务器启动失败${NC}"
        echo "服务器日志："
        cat server.log | tail -10
        exit 1
    fi
}

# 启动隧道客户端
start_tunnel_client() {
    echo -e "${BLUE}启动隧道客户端...${NC}"
    
    cd "$WORKDIR"
    ./xtunnel client --config test_port_mapping.yaml > client.log 2>&1 &
    TUNNEL_CLIENT_PID=$!
    
    sleep 5
    
    # 检查端口映射是否创建成功
    if grep -q "Port mapping created successfully" client.log; then
        echo -e "${GREEN}隧道客户端启动成功 (PID: $TUNNEL_CLIENT_PID)${NC}"
        echo -e "${GREEN}端口映射创建成功${NC}"
    else
        echo -e "${RED}隧道客户端启动失败或端口映射创建失败${NC}"
        echo "客户端日志："
        cat client.log | tail -10
        exit 1
    fi
}

# 执行功能测试
run_tests() {
    echo -e "${BLUE}开始功能测试...${NC}"
    
    echo ""
    echo -e "${YELLOW}测试 1: 直接连接到客户端服务${NC}"
    echo "URL: http://localhost:$TEST_SERVER_PORT"
    
    if response=$(curl -s "http://localhost:$TEST_SERVER_PORT"); then
        echo -e "${GREEN}✓ 直接连接成功${NC}"
        echo "响应："
        echo "$response" | sed 's/^/  /'
    else
        echo -e "${RED}✗ 直接连接失败${NC}"
    fi
    
    echo ""
    echo -e "${YELLOW}测试 2: 通过反向端口映射连接${NC}"
    echo "URL: http://localhost:$TEST_MAPPING_PORT (映射到客户端 $TEST_SERVER_PORT)"
    
    if response=$(curl -s "http://localhost:$TEST_MAPPING_PORT"); then
        echo -e "${GREEN}✓ 反向端口映射连接成功${NC}"
        echo "响应："
        echo "$response" | sed 's/^/  /'
    else
        echo -e "${RED}✗ 反向端口映射连接失败${NC}"
    fi
    
    echo ""
    echo -e "${YELLOW}测试 3: 多次连接稳定性测试${NC}"
    success_count=0
    total_tests=5
    
    for i in $(seq 1 $total_tests); do
        if curl -s "http://localhost:$TEST_MAPPING_PORT" > /dev/null; then
            echo -e "${GREEN}✓ 连接 $i 成功${NC}"
            ((success_count++))
        else
            echo -e "${RED}✗ 连接 $i 失败${NC}"
        fi
        sleep 1
    done
    
    echo -e "${BLUE}稳定性测试结果: $success_count/$total_tests 成功${NC}"
    
    echo ""
    echo -e "${YELLOW}测试 4: 服务器状态检查${NC}"
    
    if status=$(curl -s "http://localhost:8080/api/status"); then
        echo -e "${GREEN}✓ 服务器状态检查成功${NC}"
        echo "状态信息："
        echo "$status" | python3 -m json.tool 2>/dev/null | sed 's/^/  /' || echo "$status" | sed 's/^/  /'
    else
        echo -e "${RED}✗ 服务器状态检查失败${NC}"
    fi
}

# 显示日志信息
show_logs() {
    echo ""
    echo -e "${YELLOW}最新日志信息:${NC}"
    
    echo ""
    echo -e "${BLUE}服务器日志 (最后10行):${NC}"
    if [ -f "$WORKDIR/server.log" ]; then
        tail -10 "$WORKDIR/server.log" | sed 's/^/  /'
    else
        echo "  无服务器日志文件"
    fi
    
    echo ""
    echo -e "${BLUE}客户端日志 (最后10行):${NC}"
    if [ -f "$WORKDIR/client.log" ]; then
        tail -10 "$WORKDIR/client.log" | sed 's/^/  /'
    else
        echo "  无客户端日志文件"
    fi
}

# 主函数
main() {
    cd "$WORKDIR" || exit 1
    
    check_dependencies
    create_test_server
    start_test_server
    start_tunnel_server
    start_tunnel_client
    
    echo ""
    echo -e "${GREEN}所有服务启动完成！${NC}"
    echo ""
    
    run_tests
    
    echo ""
    echo -e "${GREEN}=======================================${NC}"
    echo -e "${GREEN}  反向端口映射功能测试完成！${NC}"
    echo -e "${GREEN}=======================================${NC}"
    
    if [ "$1" != "--no-logs" ]; then
        show_logs
    fi
    
    echo ""
    echo -e "${YELLOW}按 Enter 键查看实时日志，或按 Ctrl+C 退出...${NC}"
    read
    
    echo -e "${BLUE}显示实时日志 (Ctrl+C 退出):${NC}"
    tail -f "$WORKDIR/server.log" "$WORKDIR/client.log" 2>/dev/null || echo "无法显示日志文件"
}

# 检查参数
if [ "$1" = "--help" ] || [ "$1" = "-h" ]; then
    echo "用法: $0 [选项]"
    echo "选项:"
    echo "  --help, -h     显示帮助信息"
    echo "  --no-logs      不显示日志信息"
    echo ""
    echo "这个脚本会测试 go-xtunnel 的反向端口映射功能。"
    echo "它会启动一个测试HTTP服务器，然后通过隧道服务器和客户端"
    echo "创建反向端口映射，最后进行功能测试。"
    exit 0
fi

main "$@"