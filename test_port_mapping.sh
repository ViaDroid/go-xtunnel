#!/bin/bash

# 测试反向端口映射功能的脚本

echo "=== 测试反向端口映射功能 ==="

# 创建测试用的HTTP服务器（模拟客户端本地服务）
create_test_server() {
    cat > test_http_server.py << 'EOF'
#!/usr/bin/env python3
import http.server
import socketserver
import threading

class TestHandler(http.server.SimpleHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.send_header('Content-type', 'text/html')
        self.end_headers()
        self.wfile.write(b'Hello from client local service on port 3000!')

    def log_message(self, format, *args):
        print(f"[Test Server] {format % args}")

PORT = 3000
httpd = socketserver.TCPServer(("", PORT), TestHandler)
print(f"[Test Server] Starting HTTP server on port {PORT}")
httpd.serve_forever()
EOF

    chmod +x test_http_server.py
}

# 启动测试HTTP服务器
start_test_server() {
    echo "启动测试HTTP服务器（端口3000）..."
    python3 test_http_server.py &
    TEST_SERVER_PID=$!
    sleep 2
    echo "测试服务器PID: $TEST_SERVER_PID"
}

# 启动隧道服务器
start_tunnel_server() {
    echo "启动隧道服务器..."
    ./xtunnel server --config test_port_mapping.yaml &
    SERVER_PID=$!
    sleep 3
    echo "隧道服务器PID: $SERVER_PID"
}

# 启动隧道客户端
start_tunnel_client() {
    echo "启动隧道客户端..."
    ./xtunnel client --config test_port_mapping.yaml &
    CLIENT_PID=$!
    sleep 3
    echo "隧道客户端PID: $CLIENT_PID"
}

# 测试连接
test_connections() {
    echo "测试连接..."
    
    echo "1. 测试直接连接到客户端服务（端口3000）："
    if curl -s http://localhost:3000; then
        echo " ✓ 直接连接成功"
    else
        echo " ✗ 直接连接失败"
    fi
    echo
    
    echo "2. 测试通过服务器反向端口映射连接（端口8081）："
    if curl -s http://localhost:8081; then
        echo " ✓ 反向端口映射连接成功"
    else
        echo " ✗ 反向端口映射连接失败"
    fi
    echo
    
    echo "3. 检查服务器状态："
    curl -s http://localhost:8080/api/status | python3 -m json.tool
    echo
}

# 清理函数
cleanup() {
    echo "清理进程..."
    if [ ! -z "$TEST_SERVER_PID" ]; then
        kill $TEST_SERVER_PID 2>/dev/null
    fi
    if [ ! -z "$SERVER_PID" ]; then
        kill $SERVER_PID 2>/dev/null
    fi
    if [ ! -z "$CLIENT_PID" ]; then
        kill $CLIENT_PID 2>/dev/null
    fi
    rm -f test_http_server.py
}

# 设置陷阱以确保清理
trap cleanup EXIT

# 主执行流程
main() {
    create_test_server
    start_test_server
    start_tunnel_server
    start_tunnel_client
    
    echo "等待所有服务启动完成..."
    sleep 5
    
    test_connections
    
    echo "测试完成，按Ctrl+C退出..."
    read -p "按回车键继续查看日志，或按Ctrl+C退出: "
    
    # 显示一段时间的日志
    echo "显示最新日志..."
    tail -f *.log 2>/dev/null || echo "没有找到日志文件"
}

# 检查依赖
if ! command -v python3 &> /dev/null; then
    echo "错误：需要python3来运行测试服务器"
    exit 1
fi

if [ ! -f "./xtunnel" ]; then
    echo "错误：xtunnel可执行文件不存在，请先编译"
    exit 1
fi

main