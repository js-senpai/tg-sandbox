import os
import unittest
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

    def test_missing_binary(self):
        with self.assertRaises(OSError):
            Sandbox.start(BINARY + ".missing")

if __name__ == "__main__":
    unittest.main()

