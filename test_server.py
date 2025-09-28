#!/usr/bin/env python3
import http.server
import socketserver
import sys

class TestHandler(http.server.SimpleHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.send_header('Content-type', 'text/plain; charset=utf-8')
        self.end_headers()
        response = f'Hello from client local service on port 3001!\n'
        response += f'Request path: {self.path}\n'
        response += f'Time: Sun Sep 28 23:08:36 CST 2025\n'
        self.wfile.write(response.encode('utf-8'))

    def log_message(self, format, *args):
        print(f"[Test Server] {format % args}")

try:
    PORT = 3001
    with socketserver.TCPServer(("", PORT), TestHandler) as httpd:
        print(f"[Test Server] Starting HTTP server on port {PORT}")
        httpd.serve_forever()
except Exception as e:
    print(f"[Test Server] Error: {e}")
    sys.exit(1)
