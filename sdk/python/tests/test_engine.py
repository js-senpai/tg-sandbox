import json
import tempfile
import sqlite3
from unittest.mock import patch
from pathlib import Path
import unittest
import urllib.error
import urllib.request

from tg_sandbox import Sandbox


class LocalEngineTests(unittest.TestCase):
    def test_start_without_binary_and_roundtrip(self):
        with Sandbox.start() as sandbox:
            self.assertEqual(sandbox.bot_api('getMe')['id'], 123456)
            incoming = sandbox.send_message('/start')
            self.assertEqual(incoming['chat']['id'], 100001)
            updates = sandbox.bot_api('getUpdates')
            self.assertEqual(updates[0]['message'], incoming)
            reply = sandbox.bot_api('sendMessage', chat_id=100001, text='Привет')
            self.assertEqual(reply['text'], 'Привет')
            self.assertEqual(len(sandbox.messages()), 2)
            self.assertEqual(sandbox.bot_api('getUpdates', offset=updates[0]['update_id'] + 1), [])

    def test_control_requires_key_and_rejects_cross_origin(self):
        with Sandbox.start() as sandbox:
            for headers, status in (({}, 401), ({'Authorization': 'Bearer ' + sandbox.config['control_key'], 'Origin': 'http://example.com'}, 403)):
                request = urllib.request.Request(sandbox.api_root + '/sandbox/v1/messages', headers=headers)
                with self.assertRaises(urllib.error.HTTPError) as error:
                    urllib.request.urlopen(request, timeout=2)
                self.assertEqual(error.exception.code, status)
            self.assertEqual(sandbox.messages(), [])

    def test_inline_callback_and_answer(self):
        with Sandbox.start() as sandbox:
            message = sandbox.bot_api("sendMessage", chat_id=100001, text="Choose",
                                      reply_markup={"inline_keyboard": [[{"text": "OK", "callback_data": "yes"}]]})
            query = sandbox.click_button(message["message_id"], 0, 0)
            self.assertEqual(query["data"], "yes")
            self.assertTrue(sandbox.bot_api("answerCallbackQuery", callback_query_id=query["id"]))
            self.assertTrue(sandbox.callbacks()[0]["answered"])

    def test_persistence_and_bot_isolation(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "state.sqlite"
            with Sandbox.start(database_path=path, timeout=60) as sandbox:
                with sandbox.create_bot("Other", "other_test_bot") as other:
                    other.send_message("child")
                    self.assertEqual(sandbox.messages(), [])
                sandbox.send_message("root")
            with Sandbox.start(database_path=path, timeout=60) as sandbox:
                self.assertEqual(sandbox.messages()[0]["text"], "root")
                with sandbox.for_bot(123457) as other:
                    self.assertEqual(other.messages()[0]["text"], "child")

    def test_mini_app_authorization_and_storage(self):
        with Sandbox.start() as sandbox:
            url = "http://127.0.0.1:8080/app"
            with self.assertRaises(RuntimeError):
                sandbox.mini_app_storage(100001, url, "set", key="name", value="hello")
            sandbox.allow_mini_app(url)
            self.assertTrue(sandbox.mini_app_storage(100001, url, "set", key="name", value="hello"))
            self.assertEqual(sandbox.mini_app_storage(100001, url, "get", keys=["name", "missing"]),
                             {"name": "hello"})
            self.assertTrue(sandbox.mini_app_storage(100001, url, "remove", keys=["name"]))
            self.assertEqual(sandbox.mini_app_storage(100001, url, "get", keys=["name"]), {})
            launch = sandbox.mini_app_launch(100001, url, auth_date=123)
            self.assertIn("hash=", launch["init_data"])
            self.assertEqual(launch["platform"], "web")
            with self.assertRaises(RuntimeError):
                sandbox.allow_mini_app("http://example.com/app")

    def test_failed_save_rolls_back_message(self):
        from tg_sandbox.engine import ApiError, LocalEngine
        engine = LocalEngine()
        try:
            with patch.object(engine, "_save", side_effect=sqlite3.OperationalError("disk full")):
                with self.assertRaises(ApiError):
                    engine.dispatch("POST", "/sandbox/v1/messages", {"text": "lost"},
                                    {"Authorization": "Bearer " + engine.key})
            self.assertEqual(engine.state["messages"], [])
            self.assertEqual(engine.state["updates"], [])
        finally:
            engine.close()

    def test_stars_checkout_and_refund(self):
        with Sandbox.start() as sandbox:
            sandbox.set_stars_balance(100001, 20)
            invoice = sandbox.send_stars_invoice(100001, title="Item", description="Test",
                                                payload="order", label="Item", amount=7)
            query = sandbox.checkout_invoice(100001, invoice["message_id"])
            self.assertTrue(sandbox.answer_pre_checkout(query["id"], True))
            self.assertEqual(sandbox.stars_balance(100001)["balance"], 13)
            payment = sandbox.messages()[-1]["successful_payment"]
            self.assertTrue(sandbox.refund_star_payment(100001, payment["telegram_payment_charge_id"]))
            self.assertEqual(sandbox.stars_balance(100001)["balance"], 20)

    def test_document_roundtrip(self):
        with Sandbox.start() as sandbox:
            message = sandbox.send_document(100001, b"hello file", "note.txt", caption="Test")
            file_id = message["document"]["file_id"]
            self.assertEqual(sandbox.download_file(file_id), b"hello file")
            with self.assertRaises(ValueError):
                sandbox.send_document(100001, b"bad", "../note.txt")

    def test_chunked_framework_multipart(self):
        from http.client import HTTPConnection
        from urllib.parse import urlsplit
        from tg_sandbox import _multipart
        import json
        with Sandbox.start() as sandbox:
            body, content_type = _multipart("document", b"chunked file", "note.txt", {"chat_id": 100001})
            endpoint = urlsplit(sandbox.api_root)
            conn = HTTPConnection(endpoint.hostname, endpoint.port, timeout=5)
            try:
                chunks = (body[i:i + 17] for i in range(0, len(body), 17))
                conn.request("POST", "/bot" + sandbox.token + "/sendDocument", chunks,
                             {"Content-Type": content_type}, encode_chunked=True)
                response = conn.getresponse()
                data = json.loads(response.read())
                self.assertEqual(response.status, 200, data)
                self.assertEqual(sandbox.download_file(data["result"]["document"]["file_id"]), b"chunked file")
            finally:
                conn.close()

    def test_subscription_renewal_refund(self):
        with Sandbox.start() as sandbox:
            sandbox.set_stars_balance(100001, 35)
            link = sandbox.create_stars_invoice_link(title="Membership", description="Local",
                                                    payload="monthly", label="Month", amount=10,
                                                    subscription_period=2592000)
            checkout = sandbox.checkout_invoice_link(100001, link)
            sandbox.answer_pre_checkout(checkout["pre_checkout_query"]["id"], True)
            first = sandbox.messages()[-1]["successful_payment"]["telegram_payment_charge_id"]
            self.assertEqual(sandbox.advance_payment_clock(2592000)["renewed_subscriptions"], 1)
            renewal = sandbox.messages()[-1]["successful_payment"]["telegram_payment_charge_id"]
            self.assertNotEqual(first, renewal)
            self.assertTrue(sandbox.refund_star_payment(100001, renewal))
            self.assertEqual(sandbox.stars_balance(100001)["balance"], 25)
            with self.assertRaises(RuntimeError):
                sandbox.refund_star_payment(100001, renewal)
            self.assertTrue(sandbox.edit_user_star_subscription(100001, first, True))

    def test_profile_and_commands(self):
        with Sandbox.start() as sandbox:
            sandbox.bot_api("setMyName", name="Local name", language_code="en")
            self.assertEqual(sandbox.bot_api("getMyName", language_code="en"), {"name": "Local name"})
            sandbox.bot_api("setMyName", name="Default name")
            self.assertEqual(sandbox.bot_api("getMe")["first_name"], "Default name")
            self.assertEqual(sandbox.bot_api("getMyName", language_code="fr"), {"name": "Default name"})
            commands = [{"command": "start", "description": "Start"}]
            sandbox.bot_api("setMyCommands", commands=commands)
            self.assertEqual(sandbox.bot_api("getMyCommands"), commands)


if __name__ == '__main__':
    unittest.main()
