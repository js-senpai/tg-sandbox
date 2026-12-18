import unittest
import threading
import time
from urllib.error import HTTPError
from urllib.request import Request, urlopen

from tg_sandbox import Sandbox


class QARegressions(unittest.TestCase):
    def test_settings_returns_account(self):
        with Sandbox.start() as s:
            result = s.update_user_settings(100001, blocked=True)
            self.assertIs(result["blocked"], True)
            self.assertEqual(result["user"]["id"], 100001)

    def test_subscription_returns_projection(self):
        with Sandbox.start() as s:
            s.set_stars_balance(100001, 25)
            link = s.create_stars_invoice_link(title="Membership", description="Local", payload="monthly", label="Month", amount=10, subscription_period=2592000)
            q = s.checkout_invoice_link(100001, link)["pre_checkout_query"]
            s.answer_pre_checkout(q["id"], True)
            charge = s.messages(100001)[-1]["successful_payment"]["telegram_payment_charge_id"]
            result = s.set_star_subscription_auto_renew(100001, charge, False)
            self.assertEqual(result, s.star_subscription(100001, charge))
            self.assertIs(result["auto_renew"], False)

    def test_one_time_keyboard_reopens_on_explicit_press(self):
        with Sandbox.start() as s:
            s.bot_api("sendMessage", chat_id=100001, text="Choose", reply_markup={"keyboard": [[{"text": "Yes"}]], "one_time_keyboard": True})
            s.press_reply_button(100001, 0, 0)
            self.assertTrue(s.reply_keyboard(100001)["hidden"])
            s.press_reply_button(100001, 0, 0)
            self.assertFalse(s.reply_keyboard(100001)["hidden"])

    def test_overlapping_poll_conflicts_and_releases(self):
        with Sandbox.start() as s:
            results = []
            poll = threading.Thread(target=lambda: results.append(s.bot_api("getUpdates", timeout=1)))
            poll.start()
            try:
                deadline = time.monotonic() + 0.8
                while not s._engine.polling and time.monotonic() < deadline:
                    time.sleep(0.005)
                self.assertTrue(s._engine.polling)
                with self.assertRaisesRegex(RuntimeError, "HTTP 409"):
                    s.bot_api("getUpdates", timeout=0)
            finally:
                poll.join(timeout=3)
            self.assertFalse(poll.is_alive())
            self.assertEqual(results, [[]])
            self.assertEqual(s.bot_api("getUpdates", timeout=0), [])

    def test_oversized_body_returns_http_error(self):
        with Sandbox.start() as s:
            req = Request(s.api_root + "/bot" + s.token + "/sendMessage", data=b"x" * (2 * 1024 * 1024), headers={"Content-Type": "application/json"})
            with self.assertRaises(HTTPError) as error:
                urlopen(req, timeout=5)
            self.assertEqual(error.exception.code, 400)
            self.assertEqual(s.messages(), [])
