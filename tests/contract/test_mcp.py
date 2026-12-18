"""Exercise the same stdio MCP contract against each implementation."""
import json
import os
import subprocess
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class HealthHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path != "/health":
            self.send_error(404)
            return
        body = b'{"ok":true,"result":{"status":"ready","protocol_version":1}}'
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


@unittest.skipUnless(os.environ.get("TG_SANDBOX_MCP"), "Set TG_SANDBOX_MCP to run the contract")
class McpContract(unittest.TestCase):
    def test_stdio_lifecycle_and_read_only_tools(self):
        server = ThreadingHTTPServer(("127.0.0.1", 0), HealthHandler)
        threading.Thread(target=server.serve_forever, daemon=True).start()
        self.addCleanup(server.server_close)
        self.addCleanup(server.shutdown)
        env = dict(os.environ, TG_SANDBOX_API_ROOT="http://127.0.0.1:" + str(server.server_port),
                   TG_SANDBOX_CONTROL_KEY="synthetic-test-key", TG_SANDBOX_MCP_READ_ONLY="1")
        frames = [
            {"jsonrpc": "2.0", "id": 1, "method": "tools/list"},
            {"jsonrpc": "2.0", "id": 2, "method": "initialize", "params": {
                "protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "test", "version": "1"}}},
            {"jsonrpc": "2.0", "method": "notifications/initialized"},
            {"jsonrpc": "2.0", "id": 3, "method": "tools/list"},
            {"jsonrpc": "2.0", "id": 4, "method": "tools/call", "params": {"name": "health"}},
            {"jsonrpc": "2.0", "id": 5, "method": "tools/call", "params": {"name": "message_send"}},
        ]
        command = json.loads(os.environ["TG_SANDBOX_MCP"])
        result = subprocess.run(command, input="".join(json.dumps(f) + "\n" for f in frames),
                                capture_output=True, text=True, env=env, timeout=20, check=True)
        responses = {r["id"]: r for r in map(json.loads, result.stdout.splitlines())}
        self.assertEqual(responses[1]["error"]["code"], -32002)
        self.assertEqual(responses[2]["result"]["protocolVersion"], "2025-06-18")
        names = {t["name"] for t in responses[3]["result"]["tools"]}
        self.assertEqual(names, {"health", "bots_list", "messages_list", "scenario_validate", "snapshot_list", "fault_list"})
        self.assertFalse(responses[4]["result"]["isError"])
        self.assertEqual(json.loads(responses[4]["result"]["content"][0]["text"])["status"], "ready")
        self.assertEqual(responses[5]["error"]["code"], -32602)

    def test_reject_remote_configuration(self):
        env = dict(os.environ, TG_SANDBOX_API_ROOT="http://example.com:1234", TG_SANDBOX_CONTROL_KEY="test")
        result = subprocess.run(json.loads(os.environ["TG_SANDBOX_MCP"]), input="", capture_output=True,
                                text=True, env=env, timeout=5)
        self.assertNotEqual(result.returncode, 0)


if __name__ == "__main__":
    unittest.main()
