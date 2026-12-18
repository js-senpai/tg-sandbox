"""Reject ambiguous or malformed JSON before mutating Bot API state."""
import json
import os
import subprocess
import unittest
import urllib.error
import urllib.request

from test_http import startup


@unittest.skipUnless(os.environ.get("TG_SANDBOX_ENGINE"), "Set TG_SANDBOX_ENGINE")
class JsonBoundaryContract(unittest.TestCase):
    def setUp(self):
        self.process, self.config = startup(json.loads(os.environ["TG_SANDBOX_ENGINE"]))
        self.addCleanup(self.stop)
        self.http = urllib.request.build_opener(urllib.request.ProxyHandler({}))

    def stop(self):
        self.process.terminate()
        try:
            self.process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            self.process.kill()
            self.process.wait()
        finally:
            self.process.stdout.close()

    def raw_send(self, raw):
        req = urllib.request.Request(
            self.config["api_root"] + "/bot" + self.config["bot_token"] + "/sendMessage",
            raw, {"Content-Type": "application/json"})
        try:
            response = self.http.open(req, timeout=5)
        except urllib.error.HTTPError as exc:
            response = exc
        with response:
            return response.status

    def test_rejects_ambiguous_malformed_and_deep_json(self):
        cases = {
            "duplicate": b'{"chat_id":100001,"text":"first","text":"second"}',
            "case variant": b'{"chat_id":100001,"text":"first","TEXT":"second"}',
            "nested duplicate": b'{"chat_id":100001,"text":"x","extra":{"a":1,"A":2}}',
            "nonfinite": b'{"chat_id":100001,"text":"x","extra":NaN}',
            "invalid utf8": b'{"chat_id":100001,"text":"\xff"}',
            "depth": b'{"chat_id":100001,"text":"x","extra":' + b'[' * 32 + b'0' + b']' * 32 + b'}',
            "trailing": b'{"chat_id":100001,"text":"x"}{}',
        }
        for name, raw in cases.items():
            with self.subTest(name=name):
                self.assertEqual(self.raw_send(raw), 400)
        self.assertEqual(self.raw_send(b'{"chat_id":100001,"text":"valid"}'), 200)


if __name__ == "__main__":
    unittest.main()
