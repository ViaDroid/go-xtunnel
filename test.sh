#!/bin/bash

# go-xtunnel 测试脚本
# 演示如何使用端口转发工具

echo "=== go-xtunnel 测试脚本 ==="
echo

# 检查是否已编译
if [ ! -f "./xtunnel" ]; then
    echo "正在编译 go-xtunnel..."
    go build -o xtunnel main.go
    if [ $? -eq 0 ]; then
        echo "✅ 编译成功"
    else
        echo "❌ 编译失败"
        exit 1
    fi
fi

echo "1. 测试基本命令"
echo "==================="
./xtunnel --help | head -5
echo

echo "2. 启动服务器（后台运行）"
echo "======================"
echo "启动命令: ./xtunnel server --port 8080 --host 0.0.0.0 --log-level info"
./xtunnel server --port 8080 --host 0.0.0.0 --log-level info &
SERVER_PID=$!
echo "服务器PID: $SERVER_PID"
echo "等待服务器启动..."
sleep 2

echo

echo "3. 测试服务器健康检查"
echo "==================="
echo "检查服务器状态..."
curl -s http://localhost:8080/health && echo " ✅ 服务器正常运行"
echo

echo "4. 查看服务器状态API"
echo "=================="
curl -s http://localhost:8080/api/status | jq . 2>/dev/null || curl -s http://localhost:8080/api/status
echo
echo

echo "5. 使用说明"
echo "==========="
echo "现在你可以在另一个终端窗口中启动客户端："
echo
echo "# 转发MySQL连接（假设远程有MySQL服务）"
echo "./xtunnel client --server ws://localhost:8080/tunnel --local-port 3306 --remote-host localhost --remote-port 3306"
echo
echo "# 转发RabbitMQ AMQP连接"
echo "./xtunnel client --server ws://localhost:8080/tunnel --local-port 5672 --remote-host mq.example.com --remote-port 5672"
echo
echo "# 转发Redis连接"
echo "./xtunnel client --server ws://localhost:8080/tunnel --local-port 6379 --remote-host cache.example.com --remote-port 6379"
echo

echo "6. 配置文件使用"
echo "============="
echo "你也可以使用配置文件："
echo "./xtunnel server --config config.yaml"
echo "./xtunnel client --config config.yaml"
echo

echo "按 Ctrl+C 停止服务器..."
echo "服务器PID: $SERVER_PID"

# 等待用户中断
trap "echo '正在停止服务器...'; kill $SERVER_PID 2>/dev/null; exit 0" SIGINT
wait $SERVER_PID