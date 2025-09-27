#!/usr/bin/env python3
# 简单的TCP测试服务器

import socket
import threading
import time
import sys

def handle_client(client_socket, client_address):
    print(f"[{time.strftime('%H:%M:%S')}] 连接来自: {client_address}")
    
    try:
        while True:
            data = client_socket.recv(1024)
            if not data:
                break
            
            message = data.decode('utf-8', errors='replace')
            print(f"[{time.strftime('%H:%M:%S')}] 收到数据: {message[:50]}...")
            
            # 回复数据
            response = f"Echo: {message}"
            client_socket.send(response.encode('utf-8'))
            
    except Exception as e:
        print(f"[{time.strftime('%H:%M:%S')}] 错误: {e}")
    finally:
        client_socket.close()
        print(f"[{time.strftime('%H:%M:%S')}] 连接关闭: {client_address}")

def start_server(port=3306):
    server_socket = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    server_socket.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    shutdown_event = threading.Event()
    client_threads = []
    
    try:
        server_socket.bind(('localhost', port))
        server_socket.listen(5)
        print(f"[{time.strftime('%H:%M:%S')}] 测试服务器启动在端口 {port}")
        
        while not shutdown_event.is_set():
            try:
                server_socket.settimeout(1.0)
                client_socket, client_address = server_socket.accept()
                client_thread = threading.Thread(
                    target=handle_client, 
                    args=(client_socket, client_address)
                )
                client_thread.start()
                client_threads.append(client_thread)
            except socket.timeout:
                continue
            
    except KeyboardInterrupt:
        print(f"\n[{time.strftime('%H:%M:%S')}] 服务器停止")
        shutdown_event.set()
    except Exception as e:
        print(f"[{time.strftime('%H:%M:%S')}] 服务器错误: {e}")
    finally:
        server_socket.close()
        for t in client_threads:
            t.join()

if __name__ == "__main__":
    port = int(sys.argv[1]) if len(sys.argv) > 1 else 3306
    start_server(port)