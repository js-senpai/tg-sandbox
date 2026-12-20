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

    def test_group_message_url_entities(self):
        gid = self.ctl("groups", {"title": "Links", "type": "supergroup", "owner_id": 100001})["chat"]["id"]
        self.ctl("groups/privacy", {"enabled": False})
        text = "/start 😀 https://example.org/a and https://example.net"
        expected = [
            {"type": "bot_command", "offset": 0, "length": 6},
            {"type": "url", "offset": 10, "length": 21},
            {"type": "url", "offset": 36, "length": 19},
        ]
        msg = self.ctl(f"groups/{gid}/messages", {"user_id": 100001, "text": text})
        self.assertEqual(msg.get("entities"), expected)
        updates = self.bot("getUpdates", {"timeout": 0})
        matching = [u["message"] for u in updates if u.get("message", {}).get("text") == text]
        self.assertEqual(len(matching), 1)
        self.assertEqual(matching[0].get("entities"), expected)
        history = self.ctl("messages?chat_id=" + str(gid))
        self.assertEqual(history[-1].get("entities"), expected)

    def test_url_entity_lifecycle_across_chat_types(self):
        text = "🚀 (https://example.org/a(1)), https://example.net/😀! https://"
        urls = ("https://example.org/a(1)", "https://example.net/😀")
        expected = [
            {"type": "url", "offset": len(text[:text.index(url)].encode("utf-16-le")) // 2,
             "length": len(url.encode("utf-16-le")) // 2}
            for url in urls
        ]

        incoming = self.ctl("messages", {"text": text})
        self.assertEqual(incoming.get("entities"), expected)
        outgoing = self.bot("sendMessage", {"chat_id": 100001, "text": text})
        self.assertEqual(outgoing.get("entities"), expected)
        edited = self.bot("editMessageText", {
            "chat_id": 100001, "message_id": outgoing["message_id"], "text": "No URL"})
        self.assertNotIn("entities", edited)

        for kind in ("supergroup", "channel"):
            gid = self.ctl("groups", {"title": kind, "type": kind, "owner_id": 100001})["chat"]["id"]
            if kind == "channel":
                self.ctl(f"groups/{gid}/members", {
                    "user_id": 123456, "status": "administrator",
                    "rights": {"can_post_messages": True, "can_edit_messages": True}})
            incoming = self.ctl(f"groups/{gid}/messages", {"user_id": 100001, "text": "No URL"})
            updated = self.ctl(f"groups/{gid}/edit", {
                "user_id": 100001, "message_id": incoming["message_id"], "text": text})
            self.assertEqual(updated.get("entities"), expected)
            outgoing = self.bot("sendMessage", {"chat_id": gid, "text": text})
            self.assertEqual(outgoing.get("entities"), expected)
            edited = self.bot("editMessageText", {
                "chat_id": gid, "message_id": outgoing["message_id"], "text": "No URL"})
            self.assertNotIn("entities", edited)

        owner, peer = self.user("Owner"), self.user("Customer")
        self.ctl("business/eligibility", {"enabled": True})
        self.ctl("business/accounts", {"user_id": owner, "enabled": True})
        cid = self.ctl("business/connections", {
            "user_id": owner, "is_enabled": True, "rights": {"can_reply": True}})["id"]
        data = {"business_connection_id": cid, "chat_id": peer}
        self.ctl("business/chats", {**data, "enabled": True})
        incoming = self.ctl("business/messages", {**data, "text": text})
        self.assertEqual(incoming.get("entities"), expected)
        outgoing = self.bot("sendMessage", {**data, "text": text})
        self.assertEqual(outgoing.get("entities"), expected)
        edited = self.ctl("business/edit", {
            **data, "message_id": incoming["message_id"], "text": "No URL"})
        self.assertNotIn("entities", edited)

    def test_child_business_after_enabling_owner_before_attach(self):
        owner = self.user("Owner")
        self.ctl("business/accounts", {"user_id": owner, "enabled": True})
        bot = self.ctl("bots", {"first_name": "Child", "username": "child_contract_bot"})
        child_id = bot["bot"]["id"]
        scope = f"bots/{child_id}/"
        self.ctl(scope + f"users/{owner}/attach", {"source_bot_id": 123456})
        data = {"user_id": owner, "is_enabled": True, "rights": {"can_reply": True}}
        self.ctl(scope + "business/connections", data, 403)
        self.ctl(scope + "business/eligibility", {"enabled": True})
        conn = self.ctl(scope + "business/connections", data)
        self.assertTrue(conn["is_enabled"])
        self.assertEqual(conn["user"]["id"], owner)
        self.assertEqual(self.ctl("business/connections"), [])
        self.assertEqual(self.call("/bot" + bot["bot_token"] + "/getBusinessConnection",
                                   {"business_connection_id": conn["id"]}), conn)
        self.ctl("business/accounts", {"user_id": owner, "enabled": False})
        self.assertFalse(self.ctl(scope + "business/connections")[0]["is_enabled"])

    def test_business_owner_status_propagates_only_to_shared_identity(self):
        owner = self.user("Owner")
        linked = self.ctl("bots", {"first_name": "Linked", "username": "linked_contract_bot"})
        separate = self.ctl("bots", {"first_name": "Separate", "username": "separate_contract_bot"})
        linked_scope = f"bots/{linked['bot']['id']}/"
        separate_scope = f"bots/{separate['bot']['id']}/"
        self.ctl(linked_scope + f"users/{owner}/attach", {"source_bot_id": 123456})
        for scope in ("", linked_scope, separate_scope):
            self.ctl(scope + "business/eligibility", {"enabled": True})
        data = {"user_id": owner, "is_enabled": True, "rights": {"can_reply": True}}
        self.ctl(linked_scope + "business/connections", data, 403)
        self.ctl("business/accounts", {"user_id": owner, "enabled": True})
        for scope in ("", linked_scope):
            self.assertIn(owner, self.ctl(scope + "business/accounts"))
            self.assertTrue(self.ctl(scope + "business/connections", data)["is_enabled"])
        self.assertNotIn(owner, self.ctl(separate_scope + "business/accounts"))
        self.ctl(separate_scope + "business/connections", data, 400)
        self.ctl(linked_scope + "business/accounts", {"user_id": owner, "enabled": False})
        for scope in ("", linked_scope):
            self.assertNotIn(owner, self.ctl(scope + "business/accounts"))
            self.assertFalse(self.ctl(scope + "business/connections")[0]["is_enabled"])
        # Fixture users have equal IDs but are local to each bot until explicitly linked.
        self.ctl("business/accounts", {"user_id": 100001, "enabled": True})
        self.ctl(separate_scope + "business/connections",
                 {"user_id": 100001, "is_enabled": True}, 403)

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
