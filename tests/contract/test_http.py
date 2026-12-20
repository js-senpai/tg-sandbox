"""Language neutral HTTP contract. Set TG_SANDBOX_ENGINE to a JSON argv array."""
import concurrent.futures
import json
import os
import queue
import subprocess
import threading
import unittest
import urllib.error
import urllib.request


def startup(command):
    process = subprocess.Popen(command, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True)
    lines = queue.Queue()
    threading.Thread(target=lambda: lines.put(process.stdout.readline()), daemon=True).start()
    try:
        config = json.loads(lines.get(timeout=15))
        if config.get("protocol_version") != 1 or not config.get("api_root", "").startswith("http://127.0.0.1:"):
            raise ValueError("Invalid startup record")
        return process, config
    except (ValueError, queue.Empty):
        process.kill()
        process.wait()
        process.stdout.close()
        raise RuntimeError("Engine did not emit a valid startup record") from None


@unittest.skipUnless(os.environ.get("TG_SANDBOX_ENGINE"), "Set TG_SANDBOX_ENGINE to run the contract")
class HttpContract(unittest.TestCase):
    def setUp(self):
        self.process, self.config = startup(json.loads(os.environ["TG_SANDBOX_ENGINE"]))
        self.addCleanup(self.stop)
        self.opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))

    def stop(self):
        self.process.terminate()
        try:
            self.process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            self.process.kill()
            self.process.wait()
        self.process.stdout.close()

    def request(self, path, data=None, key=None):
        headers = {}
        if key is not None:
            headers["Authorization"] = "Bearer " + key
        body = None
        if data is not None:
            body = json.dumps(data, ensure_ascii=False).encode("utf-8")
            headers["Content-Type"] = "application/json"
        req = urllib.request.Request(self.config["api_root"] + path, body, headers)
        try:
            response = self.opener.open(req, timeout=5)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            return response.status, json.load(response)

    def bot(self, method, data=None):
        return self.request("/bot" + self.config["bot_token"] + "/" + method, data)

    def control(self, path, data=None):
        return self.request("/sandbox/v1/" + path, data, self.config["control_key"])

    def test_identity_and_control_authentication(self):
        status, body = self.bot("getMe")
        self.assertEqual(status, 200)
        self.assertTrue(body["result"]["is_bot"])
        self.assertEqual(body["result"]["id"], 123456)
        self.assertEqual(self.request("/sandbox/v1/messages")[0], 401)
        self.assertEqual(self.request("/sandbox/v1/messages", key="wrong")[0], 401)
        self.assertEqual(self.request("/botwrong/getMe")[0], 401)

    def test_bot_api_method_names_are_case_insensitive(self):
        status, body = self.bot("GETME")
        self.assertEqual(status, 200)
        self.assertEqual(body, self.bot("getMe")[1])
        status, body = self.bot("sEnDmEsSaGe", {"chat_id": 100001, "text": "Mixed case"})
        self.assertEqual(status, 200)
        self.assertEqual(body["result"]["text"], "Mixed case")
        self.assertEqual(self.bot("gEtUpDaTeS", {"timeout": 0})[0], 200)
        canonical = self.bot("unknownMethod", {})
        mixed = self.bot("UnKnOwNmEtHoD", {})
        self.assertEqual(canonical[0], 404)
        self.assertEqual(mixed, canonical)

    def test_message_roundtrip_and_offset(self):
        status, body = self.control("messages", {"text": "Привет 👋"})
        self.assertEqual(status, 200)
        self.assertEqual(body["result"]["chat"]["id"], 100001)
        status, body = self.bot("getUpdates", {"timeout": 0})
        self.assertEqual(status, 200)
        update = body["result"][0]
        self.assertEqual(update["message"]["text"], "Привет 👋")
        self.assertEqual(self.bot("sendMessage", {"chat_id": 100001, "text": "Ответ"})[0], 200)
        status, body = self.bot("getUpdates", {"offset": update["update_id"] + 1, "timeout": 0})
        self.assertEqual((status, body["result"]), (200, []))
        status, body = self.control("messages")
        self.assertEqual(status, 200)
        self.assertEqual([m["text"] for m in body["result"]], ["Привет 👋", "Ответ"])

    def test_invalid_requests_do_not_mutate_history(self):
        self.assertEqual(self.bot("sendMessage", {"chat_id": 100001, "text": ""})[0], 400)
        self.assertEqual(self.bot("sendMessage", {"chat_id": 999999, "text": "no"})[0], 400)
        self.assertEqual(self.bot("getUpdates", {"limit": 101})[0], 400)
        self.assertEqual(self.control("messages")[1]["result"], [])

    def test_virtual_user_must_start_before_bot_can_send(self):
        status, body = self.control("users", {"first_name": "Alice"})
        self.assertEqual(status, 200)
        user_id = body["result"]["user"]["id"]
        self.assertEqual(self.bot("sendMessage", {"chat_id": user_id, "text": "early"})[0], 403)
        self.assertEqual(self.control("messages", {"user_id": user_id, "text": "/start"})[0], 200)
        self.assertEqual(self.bot("sendMessage", {"chat_id": user_id, "text": "hello"})[0], 200)

    def test_settings_mutation_returns_account(self):
        status, body = self.control("users/100001/settings", {"blocked": True})
        self.assertEqual(status, 200)
        self.assertEqual(body["result"]["user"]["id"], 100001)
        self.assertIs(body["result"]["blocked"], True)

    def test_subscription_mutation_returns_projection(self):
        self.assertEqual(self.control("payments/balance", {"user_id": 100001, "balance": 25})[0], 200)
        status, body = self.bot("createInvoiceLink", {
            "title": "Membership", "description": "Local", "payload": "monthly",
            "currency": "XTR", "provider_token": "", "prices": [{"label": "Month", "amount": 10}],
            "subscription_period": 2592000})
        self.assertEqual(status, 200)
        status, body = self.control("payments/link-checkout", {"user_id": 100001, "link": body["result"]})
        self.assertEqual(status, 200)
        query_id = body["result"]["pre_checkout_query"]["id"]
        self.assertEqual(self.bot("answerPreCheckoutQuery", {"pre_checkout_query_id": query_id, "ok": True})[0], 200)
        charge = self.control("messages")[1]["result"][-1]["successful_payment"]["telegram_payment_charge_id"]
        fields = {"user_id": 100001, "telegram_payment_charge_id": charge}
        status, body = self.control("payments/subscription", {**fields, "auto_renew": False})
        self.assertEqual(status, 200)
        self.assertIs(body["result"]["auto_renew"], False)
        self.assertEqual(body["result"], self.control("payments/subscription", fields)[1]["result"])

    def test_concurrent_messages_have_unique_ids(self):
        def send(index):
            return self.bot("sendMessage", {"chat_id": 100001, "text": str(index)})
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
            results = list(pool.map(send, range(20)))
        self.assertTrue(all(status == 200 for status, _ in results))
        ids = [body["result"]["message_id"] for _, body in results]
        self.assertEqual(len(set(ids)), 20)
        self.assertEqual(len(self.control("messages")[1]["result"]), 20)

    def test_business_connection_and_reply_window(self):
        peer = self.control("users", {"first_name": "Peer"})[1]["result"]["user"]["id"]
        self.assertEqual(self.control("business/eligibility", {"enabled": True})[0], 200)
        self.assertEqual(self.control("business/accounts", {"user_id": 100001, "enabled": True})[0], 200)
        status, body = self.control("business/connections", {
            "user_id": 100001, "is_enabled": True,
            "rights": {"can_reply": True, "can_read_messages": True, "can_delete_all_messages": True}})
        self.assertEqual(status, 200)
        connection = body["result"]["id"]
        self.assertEqual(self.control("business/chats", {
            "business_connection_id": connection, "chat_id": peer, "enabled": True})[0], 200)
        incoming = {"business_connection_id": connection, "chat_id": peer, "text": "Hello"}
        self.assertEqual(self.bot("sendMessage", incoming)[0], 403)
        status, body = self.control("business/messages", incoming)
        self.assertEqual(status, 200)
        message_id = body["result"]["message_id"]
        self.assertEqual(self.bot("readBusinessMessage", {
            "business_connection_id": connection, "chat_id": peer, "message_id": message_id})[0], 200)
        self.assertEqual(self.bot("sendMessage", dict(incoming, text="Reply"))[0], 200)
        self.assertEqual(self.control("business/clock", {"advance_seconds": 86400})[0], 200)
        self.assertEqual(self.bot("sendMessage", dict(incoming, text="Too late"))[0], 403)

    def test_group_membership_and_messages(self):
        status, body = self.control("groups", {"title": "Test group", "type": "supergroup", "owner_id": 100001})
        self.assertEqual(status, 200)
        gid = body["result"]["chat"]["id"]
        self.assertLess(gid, 0)
        status, body = self.bot("getChat", {"chat_id": gid})
        self.assertEqual((status, body["result"]["title"]), (200, "Test group"))
        self.assertEqual(self.bot("getChatMemberCount", {"chat_id": gid})[1]["result"], 2)
        self.assertEqual(self.control(f"groups/{gid}/messages", {"user_id": 100001, "text": "Hello"})[0], 200)
        status, body = self.bot("sendMessage", {"chat_id": gid, "text": "Reply"})
        self.assertEqual(status, 200)
        self.assertEqual(body["result"]["chat"]["id"], gid)
        self.assertEqual(self.bot("banChatMember", {"chat_id": gid, "user_id": 100001})[0], 403)


if __name__ == "__main__":
    unittest.main()
