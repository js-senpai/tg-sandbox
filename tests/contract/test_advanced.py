"""Shared security and state contracts for advanced local features."""
import json
import os
import queue
import subprocess
import threading
import unittest
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from test_http import startup


@unittest.skipUnless(os.environ.get("TG_SANDBOX_ENGINE"), "Set TG_SANDBOX_ENGINE")
class AdvancedContract(unittest.TestCase):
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

    def request(self, path, data=None, control=False):
        headers = {}
        if control:
            headers["Authorization"] = "Bearer " + self.config["control_key"]
        if data is not None:
            headers["Content-Type"] = "application/json"
        req = urllib.request.Request(self.config["api_root"] + path,
                                     None if data is None else json.dumps(data).encode(), headers)
        try:
            response = self.http.open(req, timeout=5)
        except urllib.error.HTTPError as exc:
            response = exc
        with response:
            return response.status, json.load(response)

    def call(self, path, data=None, control=False, status=200):
        actual, result = self.request(path, data, control)
        self.assertEqual(actual, status, result)
        return result.get("result")

    def ctl(self, path, data=None, status=200):
        return self.call("/sandbox/v1/" + path, data, True, status)

    def bot(self, method, data=None, status=200):
        return self.call("/bot" + self.config["bot_token"] + "/" + method, data, status=status)

    def user(self, name):
        return self.ctl("users", {"first_name": name})["user"]["id"]

    def test_channel_permissions_and_history(self):
        owner = self.user("Publisher")
        gid = self.ctl("groups", {"title": "Channel", "type": "channel", "owner_id": owner})["chat"]["id"]
        self.bot("sendMessage", {"chat_id": gid, "text": "denied"}, 403)
        post = self.ctl(f"groups/{gid}/messages", {"user_id": owner, "text": "Announcement"})
        self.assertEqual(post["sender_chat"]["id"], gid)
        self.assertNotIn("from", post)
        self.ctl(f"groups/{gid}/members", {"user_id": 123456, "status": "administrator",
                                          "rights": {"can_post_messages": True, "can_edit_messages": True,
                                                     "can_delete_messages": True}})
        self.bot("editMessageText", {"chat_id": gid, "message_id": post["message_id"], "text": "Edited"})
        self.bot("deleteMessage", {"chat_id": gid, "message_id": post["message_id"]})
        self.assertEqual(self.ctl("messages?chat_id=" + str(gid)), [])

    def test_business_rights_and_window(self):
        owner, peer = self.user("Owner"), self.user("Customer")
        self.ctl("business/connections", {"user_id": owner, "is_enabled": True, "rights": {"can_reply": True}}, 403)
        self.ctl("business/eligibility", {"enabled": True})
        self.ctl("business/accounts", {"user_id": owner, "enabled": True})
        conn = self.ctl("business/connections", {"user_id": owner, "is_enabled": True, "rights": {"can_reply": True}})
        cid = conn["id"]
        data = {"business_connection_id": cid, "chat_id": peer, "text": "Hello"}
        self.ctl("business/messages", data, 403)
        self.ctl("business/chats", {"business_connection_id": cid, "chat_id": peer, "enabled": True})
        self.bot("sendMessage", data, 403)
        self.ctl("business/messages", data)
        reply = self.bot("sendMessage", data)
        self.assertEqual(reply["from"]["id"], owner)
        self.assertEqual(reply["sender_business_bot"]["id"], 123456)
        self.ctl("business/clock", {"advance_seconds": 86400})
        self.bot("sendMessage", data, 403)
        self.assertEqual(len(self.ctl("business/messages?business_connection_id=" + cid)), 2)
        self.assertEqual(self.ctl("messages"), [])

    def test_stars_checkout_and_replay(self):
        uid = self.user("Buyer")
        self.ctl("messages", {"user_id": uid, "text": "/start"})
        invoice = {"chat_id": uid, "title": "Product", "description": "Local",
                   "payload": "order-1", "currency": "XTR", "provider_token": "",
                   "prices": [{"label": "Product", "amount": 25}]}
        msg = self.bot("sendInvoice", invoice)
        checkout = {"user_id": uid, "message_id": msg["message_id"]}
        self.ctl("payments/checkout", checkout, 403)
        self.ctl("payments/balance", {"user_id": uid, "balance": 100})
        query = self.ctl("payments/checkout", checkout)
        self.ctl("payments/checkout", checkout, 409)
        answer = {"pre_checkout_query_id": query["id"], "ok": True}
        self.bot("answerPreCheckoutQuery", answer)
        self.bot("answerPreCheckoutQuery", answer, 400)
        self.assertEqual(self.ctl("payments/balance?user_id=" + str(uid))["balance"], 75)
        self.assertEqual(self.bot("getMyStarBalance")["amount"], 25)

    def test_mini_app_allowlist_and_signature(self):
        body = {"user_id": 100001, "url": "http://127.0.0.1:3000/app",
                "auth_date": 1700000000, "start_param": "fixture", "platform": "ios",
                "color_scheme": "dark", "viewport_height": 640, "viewport_width": 390}
        self.ctl("mini-app/launch", body, 403)
        for url in ("http://localhost:3000/app", "http://127.0.0.1:3000/../app",
                    "http://127.0.0.1:3000/%61pp", "http://127.0.0.1:3000/app?x=1"):
            self.ctl("mini-app/allow", {"url": url}, 400)
        self.ctl("mini-app/allow", {"url": body["url"]})
        launch = self.ctl("mini-app/launch", body)
        from urllib.parse import parse_qs
        import hashlib
        import hmac
        fields = {k: v[0] for k, v in parse_qs(launch["init_data"]).items()}
        signature = fields.pop("hash")
        secret = hmac.new(b"WebAppData", self.config["bot_token"].encode(), hashlib.sha256).digest()
        check = "\n".join(k + "=" + fields[k] for k in sorted(fields))
        self.assertEqual(signature, hmac.new(secret, check.encode(), hashlib.sha256).hexdigest())
        self.ctl("mini-app/allow", {"url": ""})
        self.ctl("mini-app/launch", body, 403)

    def test_webhook_requires_exact_allowlist_and_delivers(self):
        received = queue.Queue()

        class Receiver(BaseHTTPRequestHandler):
            def do_POST(self):
                received.put((self.path, self.headers.get("X-Telegram-Bot-Api-Secret-Token"),
                              json.loads(self.rfile.read(int(self.headers["Content-Length"])))))
                self.send_response(204)
                self.end_headers()

            def log_message(self, *args):
                pass

        server = ThreadingHTTPServer(("127.0.0.1", 0), Receiver)
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        self.addCleanup(server.server_close)
        self.addCleanup(server.shutdown)
        url = f"http://127.0.0.1:{server.server_port}/hook"
        self.bot("setWebhook", {"url": url}, 403)
        self.ctl("webhook/allow", {"url": "http://localhost:3000/hook"}, 400)
        self.ctl("webhook/allow", {"url": url})
        self.bot("setWebhook", {"url": url, "secret_token": "fixture_secret", "max_connections": 1})
        self.bot("getUpdates", {}, 409)
        self.ctl("messages", {"text": "webhook"})
        path, secret, update = received.get(timeout=8)
        self.assertEqual((path, secret, update["message"]["text"]), ("/hook", "fixture_secret", "webhook"))
        self.bot("deleteWebhook", {})
        self.bot("getUpdates", {})


if __name__ == "__main__":
    unittest.main()
