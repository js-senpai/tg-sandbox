import os
import unittest
import tempfile
from pathlib import Path
from tg_sandbox import Sandbox

BINARY = os.environ["TG_SANDBOX_BINARY"]

class SandboxTests(unittest.TestCase):
    def test_roundtrip_attach_isolation(self):
        with Sandbox.start(BINARY) as a:
            with Sandbox.attach(a.config) as b:
                self.assertEqual(a.config["protocol_version"], 1)
                self.assertTrue(b.bot_api("getMe")["is_bot"])
                b.send_message("/start")
                updates = a.bot_api("getUpdates", timeout=0)
                self.assertEqual(updates[0]["message"]["text"], "/start")
                a.bot_api("sendMessage", chat_id=100001, text="Hello")
                self.assertEqual([m["text"] for m in b.messages()], ["/start", "Hello"])
                self.assertEqual(a.adapters.ptb()["base_url"], a.config["api_root"] + "/bot")
                with self.assertRaises(Exception):
                    Sandbox.attach({**a.config, "control_key": "bad"})
                with self.assertRaises(ValueError):
                    Sandbox.attach({**a.config, "api_root": "https://example.com"})
            self.assertEqual(len(a.messages()), 2)
            with Sandbox.start(BINARY) as c:
                self.assertEqual(c.messages(), [])
        a.close()
        with self.assertRaises(RuntimeError):
            a.messages()

    def test_inline_callback(self):
        with Sandbox.start(BINARY) as s:
            message = s.bot_api("sendMessage", chat_id=100001, text="Choose",
                                reply_markup={"inline_keyboard":[[{"text":"Confirm","callback_data":"confirm"}]]})
            query = s.click_button(message["message_id"], 0, 0)
            self.assertEqual(query["data"], "confirm")
            updates = s.bot_api("getUpdates", timeout=0)
            self.assertEqual(updates[0]["callback_query"]["id"], query["id"])
            s.bot_api("answerCallbackQuery", callback_query_id=query["id"], text="Confirmed")
            self.assertEqual(s.callbacks(), [{"id":query["id"],"answered":True,"text":"Confirmed","show_alert":False}])

    def test_persistent_restart(self):
        with tempfile.TemporaryDirectory() as temp:
            db = Path(temp) / "sandbox.sqlite"
            with Sandbox.start(BINARY, database_path=db) as s:
                token = s.token
                s.send_message("/start")
                s.bot_api("sendMessage", chat_id=100001, text="Saved")
            with Sandbox.start(BINARY, database_path=db) as s:
                self.assertNotEqual(s.token, token)
                self.assertEqual([m["text"] for m in s.messages()], ["/start", "Saved"])
                self.assertEqual(s.bot_api("getUpdates")[0]["message"]["text"], "/start")
                s.bot_api("getUpdates", offset=2)
            with Sandbox.start(BINARY, database_path=db) as s:
                self.assertEqual(s.bot_api("getUpdates"), [])

    def test_missing_binary(self):
        with self.assertRaises(OSError):
            Sandbox.start(BINARY + ".missing")

if __name__ == "__main__":
    unittest.main()

