#!/bin/bash

# 隧道测试脚本

echo "🔧 启动隧道测试"
echo "================"

# 清理之前的进程
echo "清理旧进程..."
pkill -f "xtunnel server" 2>/dev/null || true
pkill -f "xtunnel client" 2>/dev/null || true
pkill -f "test_server.py" 2>/dev/null || true

sleep 2

# 启动测试服务器
echo "1. 启动测试服务器 (端口30306)..."
python3 test_server.py 30306 &
TEST_SERVER_PID=$!
sleep 2

# 启动隧道服务器
echo "2. 启动隧道服务器 (端口8080)..."
./xtunnel server --host 0.0.0.0 --port 8080 --log-level info > tunnel_server.log 2>&1 &
TUNNEL_SERVER_PID=$!
sleep 2

# 启动隧道客户端
echo "3. 启动隧道客户端 (本地30306 -> 远程3307)..."
./xtunnel client --server ws://localhost:8080/tunnel --local-port 30306 --remote-host localhost --remote-port 3307 --log-level info > tunnel_client.log 2>&1 &
TUNNEL_CLIENT_PID=$!
sleep 3

# 验证服务
echo "4. 验证服务状态..."
echo "   测试服务器: $(lsof -i :3307 | grep LISTEN | wc -l) (应该为1)"
echo "   隧道服务器: $(curl -s http://localhost:8080/health)"
echo "   隧道客户端: $(lsof -i :30306 | grep LISTEN | wc -l) (应该为1)"

# 测试连接
echo "5. 测试隧道连接..."
echo "Hello Tunnel Test $(date)" | nc -w 5 localhost 30306 > test_result.txt 2>&1 &
NC_PID=$!

# 等待测试完成
sleep 6
kill $NC_PID 2>/dev/null || true

echo "6. 测试结果:"
if [ -f test_result.txt ] && [ -s test_result.txt ]; then
    echo "   ✅ 连接成功!"
    echo "   响应: $(cat test_result.txt)"
else
    echo "   ❌ 连接失败或无响应"
fi

# 显示日志
echo ""
echo "7. 隧道服务器日志:"
echo "----------------"
tail -5 tunnel_server.log

echo ""
echo "8. 隧道客户端日志:"
echo "----------------" 
tail -5 tunnel_client.log

# 清理
cleanup() {
    echo ""
    echo "🧹 清理进程..."
    kill $TEST_SERVER_PID $TUNNEL_SERVER_PID $TUNNEL_CLIENT_PID 2>/dev/null || true
    rm -f test_result.txt
}

trap cleanup EXIT

echo ""
echo "✅ 测试完成! 按回车键退出..."
read