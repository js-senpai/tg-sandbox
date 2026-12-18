"""Validate request header boundaries and security headers on the local server."""
import http.client
import json
import os
import subprocess
import unittest
from urllib.parse import urlsplit

from test_http import startup


@unittest.skipUnless(os.environ.get("TG_SANDBOX_ENGINE"), "Set TG_SANDBOX_ENGINE")
class HttpSecurityContract(unittest.TestCase):
    def setUp(self):
        self.process, self.config = startup(json.loads(os.environ["TG_SANDBOX_ENGINE"]))
        self.addCleanup(self.stop)
        self.port = urlsplit(self.config["api_root"]).port

    def stop(self):
        self.process.terminate()
        try:
            self.process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            self.process.kill()
            self.process.wait()
        finally:
            self.process.stdout.close()

    def post(self, headers):
        conn = http.client.HTTPConnection("127.0.0.1", self.port, timeout=5)
        try:
            body = b'{"text":"test"}'
            conn.putrequest("POST", "/sandbox/v1/messages")
            conn.putheader("Content-Type", "application/json")
            conn.putheader("Content-Length", str(len(body)))
            for key, value in headers:
                conn.putheader(key, value)
            conn.endheaders(body)
            response = conn.getresponse()
            response.read()
            return response.status, dict(response.getheaders())
        finally:
            conn.close()

    def test_rejects_ambiguous_origins_and_authorization(self):
        auth = "Bearer " + self.config["control_key"]
        origin = self.config["api_root"]
        for headers, status in [
            ([("Authorization", auth), ("Origin", "")], 403),
            ([("Authorization", auth), ("Origin", "null")], 403),
            ([("Authorization", auth), ("Origin", origin), ("Origin", origin)], 403),
            ([("Authorization", auth), ("Authorization", "Bearer wrong")], 401),
            ([("Authorization", auth), ("Authorization", auth)], 401),
        ]:
            with self.subTest(headers=[key for key, _ in headers]):
                self.assertEqual(self.post(headers)[0], status)
        status, headers = self.post([("Authorization", auth), ("Origin", origin)])
        self.assertEqual(status, 200)
        self.assertEqual(headers["X-Content-Type-Options"], "nosniff")
        self.assertEqual(headers["X-Frame-Options"], "DENY")
        self.assertEqual(headers["Referrer-Policy"], "no-referrer")
        self.assertIn("frame-ancestors 'none'", headers["Content-Security-Policy"])


if __name__ == "__main__":
    unittest.main()
