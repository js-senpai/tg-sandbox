"""Validation errors for missing required Bot API parameters."""
import json
import os
import subprocess
import unittest
import urllib.error
import urllib.request

from test_http import startup


@unittest.skipUnless(os.environ.get("TG_SANDBOX_ENGINE"), "Set TG_SANDBOX_ENGINE")
class ErrorContract(unittest.TestCase):
    def test_missing_parameters_match_reference(self):
        process, config = startup(json.loads(os.environ["TG_SANDBOX_ENGINE"]))
        try:
            http = urllib.request.build_opener(urllib.request.ProxyHandler({}))
            expected = {
                "setWebhook": "invalid or unsupported local webhook configuration",
                "editMessageText": "invalid chat or message",
                "editMessageReplyMarkup": "invalid chat or message",
                "deleteMessage": "invalid chat or message",
                "deleteMessages": "invalid deletion parameters",
                "answerCallbackQuery": "invalid or unsupported callback answer",
                "sendDocument": "invalid chat", "sendPhoto": "invalid chat",
                "sendMediaGroup": "invalid chat", "editMessageCaption": "invalid chat or message",
                "getFile": "invalid file parameters",
                **dict.fromkeys(("getChat", "getChatMember", "getChatMemberCount", "getChatAdministrators"), "invalid chat parameters"),
                **dict.fromkeys(("banChatMember", "unbanChatMember", "restrictChatMember", "promoteChatMember", "setChatPermissions"), "invalid chat or user"),
                **dict.fromkeys(("setChatTitle", "setChatDescription", "leaveChat"), "invalid group or channel ID"),
                "getBusinessConnection": "invalid business connection parameters",
                "readBusinessMessage": "invalid read parameters",
                "deleteBusinessMessages": "invalid business delete parameters",
                "setMyCommands": "invalid or unsupported bot commands",
                "createInvoiceLink": "invalid Stars invoice link",
                "answerPreCheckoutQuery": "invalid checkout answer",
                "refundStarPayment": "invalid refund parameters",
                "editUserStarSubscription": "invalid subscription parameters",
            }
            for method, description in expected.items():
                with self.subTest(method=method):
                    req = urllib.request.Request(config["api_root"] + "/bot" + config["bot_token"] + "/" + method,
                                                 b"{}", {"Content-Type": "application/json"})
                    try:
                        response = http.open(req, timeout=5)
                    except urllib.error.HTTPError as error:
                        response = error
                    with response:
                        self.assertEqual(response.status, 400)
                        self.assertEqual(json.load(response)["description"], "Bad Request: " + description)
        finally:
            process.terminate()
            try:
                process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()
            process.stdout.close()
