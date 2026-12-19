"""Regression coverage for the independent 0.2.1 QA audit findings."""
import json
import os
import subprocess
import unittest

from test_http import startup


@unittest.skipUnless(os.environ.get("TG_SANDBOX_ENGINE"), "Set TG_SANDBOX_ENGINE")
class AuditRegressions(unittest.TestCase):
    def setUp(self):
        self.process, self.config = startup(json.loads(os.environ["TG_SANDBOX_ENGINE"]))
        self.addCleanup(self.stop)

    def stop(self):
        self.process.terminate()
        try:
            self.process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            self.process.kill()
            self.process.wait()
        self.process.stdout.close()

    def request(self, path, data=None, control=False, status=200):
        import urllib.error
        import urllib.request

        headers = {}
        if control:
            headers["Authorization"] = "Bearer " + self.config["control_key"]
        if data is not None:
            headers["Content-Type"] = "application/json"
        req = urllib.request.Request(
            self.config["api_root"] + path,
            None if data is None else json.dumps(data).encode(), headers)
        try:
            response = urllib.request.build_opener(urllib.request.ProxyHandler({})).open(req, timeout=5)
        except urllib.error.HTTPError as exc:
            response = exc
        with response:
            actual = response.status
            body = json.load(response)
        self.assertEqual(actual, status, body)
        return body

    def bot(self, method, data=None, status=200):
        return self.request("/bot" + self.config["bot_token"] + "/" + method, data, status=status)

    def ctl(self, path, data=None, status=200):
        return self.request("/sandbox/v1/" + path, data, control=True, status=status)

    def user(self, name):
        return self.ctl("users", {"first_name": name})["result"]["user"]["id"]

    def test_private_delete_messages(self):
        self.bot("sendMessage", {"chat_id": 100001, "text": "one"})
        self.bot("sendMessage", {"chat_id": 100001, "text": "two"})
        self.bot("deleteMessages", {"chat_id": 100001, "message_ids": [1, 99]}, status=400)
        self.assertEqual(len(self.ctl("messages?chat_id=100001")["result"]), 2)
        self.bot("deleteMessages", {"chat_id": 100001, "message_ids": [1, 2]})
        history = self.ctl("messages?chat_id=100001")["result"]
        self.assertEqual(history, [])

    def test_promote_accepts_can_pin_messages_and_domain_error(self):
        owner, target = self.user("Group owner"), self.user("Group member")
        group = self.ctl("groups", {"title": "Audit group", "type": "supergroup", "owner_id": owner})["result"]
        gid = group["chat"]["id"]
        self.ctl(f"groups/{gid}/members", {
            "user_id": 123456, "status": "administrator",
            "rights": {"can_promote_members": True, "can_pin_messages": True}})
        self.ctl(f"groups/{gid}/members", {"user_id": target, "status": "member"})
        self.bot("promoteChatMember", {
            "chat_id": gid, "user_id": target,
            "can_pin_messages": True})
        member = self.bot("getChatMember", {"chat_id": gid, "user_id": target})["result"]
        self.assertIs(member["can_pin_messages"], True)
        self.bot("promoteChatMember", {"chat_id": gid, "user_id": 999999}, status=400)
        error = self.bot("promoteChatMember", {
            "chat_id": gid, "user_id": target, "unknown_right": True}, 400)
        self.assertIn("group parameters", error["description"].lower())

    def test_business_send_message_can_reply_with_parameters(self):
        peer = self.user("Business customer")
        self.ctl("business/eligibility", {"enabled": True})
        self.ctl("business/accounts", {"user_id": 100001, "enabled": True})
        connection = self.ctl("business/connections", {
            "user_id": 100001, "is_enabled": True,
            "rights": {"can_reply": True}})["result"]["id"]
        self.ctl("business/chats", {
            "business_connection_id": connection, "chat_id": peer, "enabled": True})
        incoming = self.ctl("business/messages", {
            "business_connection_id": connection, "chat_id": peer, "text": "Question"})["result"]
        other_peer = self.user("Other business customer")
        self.ctl("business/chats", {
            "business_connection_id": connection, "chat_id": other_peer, "enabled": True})
        other_message = self.ctl("business/messages", {
            "business_connection_id": connection, "chat_id": other_peer, "text": "Other question"})["result"]
        self.bot("sendMessage", {
            "business_connection_id": connection, "chat_id": peer, "text": "Wrong reply",
            "reply_parameters": {"message_id": other_message["message_id"]}}, status=400)
        reply = self.bot("sendMessage", {
            "business_connection_id": connection, "chat_id": peer, "text": "Answer",
            "reply_parameters": {"message_id": incoming["message_id"]}})["result"]
        self.assertEqual(reply["reply_to_message"]["message_id"], incoming["message_id"])

    def test_cloud_storage_get_omits_removed_and_missing_keys(self):
        url = "http://127.0.0.1:3000/app"
        self.ctl("mini-app/allow", {"url": url})
        base = {"user_id": 100001, "url": url}
        self.ctl("mini-app/storage", {**base, "operation": "set", "key": "cart", "value": "item"})
        self.ctl("mini-app/storage", {**base, "operation": "remove", "keys": ["cart"]})
        values = self.ctl("mini-app/storage", {**base, "operation": "get", "keys": ["cart", "missing"]})["result"]
        self.assertEqual(values, {})

    def test_subscription_bot_un_cancel_does_not_enable_auto_renew(self):
        uid = 100001
        self.ctl("payments/balance", {"user_id": uid, "balance": 25})
        invoice = self.bot("createInvoiceLink", {
            "title": "Membership", "description": "Local", "payload": "monthly",
            "currency": "XTR", "provider_token": "", "prices": [{"label": "Month", "amount": 10}],
            "subscription_period": 2592000})["result"]
        checkout = self.ctl("payments/link-checkout", {"user_id": uid, "link": invoice})["result"]
        self.bot("answerPreCheckoutQuery", {
            "pre_checkout_query_id": checkout["pre_checkout_query"]["id"], "ok": True})
        charge = self.ctl("messages")["result"][-1]["successful_payment"]["telegram_payment_charge_id"]
        fields = {"user_id": uid, "telegram_payment_charge_id": charge}
        self.bot("editUserStarSubscription", {**fields, "is_canceled": True})
        self.ctl("payments/subscription", {**fields, "auto_renew": True}, status=409)
        self.bot("editUserStarSubscription", {**fields, "is_canceled": False})
        state = self.ctl("payments/subscription", fields)["result"]
        self.assertIs(state["bot_canceled"], False)
        self.assertIs(state["auto_renew"], False)
        self.ctl("payments/subscription", {**fields, "auto_renew": True})


if __name__ == "__main__":
    unittest.main()
