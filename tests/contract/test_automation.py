"""Shared automation and diagnostic isolation contracts."""
import json
import os
import subprocess
import unittest
import urllib.error
import urllib.request

from test_http import startup


@unittest.skipUnless(os.environ.get("TG_SANDBOX_ENGINE"), "Set TG_SANDBOX_ENGINE")
class AutomationContract(unittest.TestCase):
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

    def call(self, path, data=None, control=False, status=200):
        headers = {"Authorization": "Bearer " + self.config["control_key"]} if control else {}
        if data is not None:
            headers["Content-Type"] = "application/json"
        req = urllib.request.Request(self.config["api_root"] + path,
                                     None if data is None else json.dumps(data).encode(), headers)
        try:
            response = self.http.open(req, timeout=5)
        except urllib.error.HTTPError as exc:
            response = exc
        with response:
            result = json.load(response)
            self.assertEqual(response.status, status, result)
            return result.get("result")

    def ctl(self, path, data=None, status=200):
        return self.call("/sandbox/v1/" + path, data, True, status)

    def bot(self, method, data=None, status=200):
        return self.call("/bot" + self.config["bot_token"] + "/" + method, data, status=status)

    def test_snapshot_restore_and_scenario_validation(self):
        plan = {"version": 1, "steps": [{"op": "send_message", "user_id": 100001, "text": "baseline"}]}
        self.ctl("scenarios/validate", plan)
        self.assertEqual(self.ctl("messages"), [])
        invalid = {"version": 1, "steps": [*plan["steps"], {"op": "fetch", "url": "http://example.com"}]}
        self.ctl("scenarios/run", invalid, 400)
        self.assertEqual(self.ctl("messages"), [])
        self.assertTrue(self.ctl("scenarios/run", plan)["passed"])
        self.ctl("snapshots", {"action": "create", "name": "baseline"})
        self.ctl("snapshots", {"action": "create", "name": "baseline"}, 409)
        self.ctl("messages", {"text": "later"})
        self.ctl("snapshots", {"action": "restore", "name": "baseline"})
        self.assertEqual([m["text"] for m in self.ctl("messages")], ["baseline"])
        self.ctl("messages", {"text": "again"})
        self.ctl("snapshots", {"action": "restore", "name": "baseline"})
        self.assertEqual([m["text"] for m in self.ctl("messages")], ["baseline"])
        self.ctl("snapshots", {"action": "delete", "name": "baseline"})
        self.ctl("snapshots", {"action": "restore", "name": "baseline"}, 404)

    def test_fault_consumption_and_trace_redaction(self):
        self.ctl("faults", {"method": "sendMessage", "kind": "rate_limit", "count": 1, "retry_after": 2})
        payload = {"chat_id": 100001, "text": "private fixture payload"}
        self.bot("sendMessage", payload, 429)
        self.assertEqual(self.ctl("messages"), [])
        self.bot("sendMessage", payload)
        self.assertEqual(self.ctl("faults"), [])
        self.bot("secretMethod", {"secret": "private fixture query"}, 404)
        traces = self.ctl("api-traces")
        encoded = json.dumps(traces)
        for secret in (self.config["bot_token"], self.config["control_key"], payload["text"], "secretMethod", "private fixture query"):
            self.assertNotIn(secret, encoded)
        self.assertEqual([t["method"] for t in traces], ["unknown", "sendMessage", "sendMessage"])
        self.assertEqual([t["http_status"] for t in traces], [404, 200, 429])
        self.assertEqual(traces[-1]["retry_after"], 2)
        self.ctl("api-traces", {"clear": True})
        self.assertEqual(self.ctl("api-traces"), [])
        self.bot("getMe")
        self.assertGreater(self.ctl("api-traces")[0]["id"], traces[0]["id"])


if __name__ == "__main__":
    unittest.main()
