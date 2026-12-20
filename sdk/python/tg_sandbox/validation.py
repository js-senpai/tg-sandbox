"""Validate required wire fields before dispatching to domain handlers."""
from .engine import bad, integer


def validate_bot_shape(method, params):
    def number(key):
        try:
            return integer(params.get(key, 0))
        except (TypeError, ValueError):
            return float("nan")

    def missing(*keys):
        return any(key not in params for key in keys)

    if method == "setWebhook" and missing("url"):
        bad("invalid or unsupported local webhook configuration")
    if (method in ("editMessageText", "editMessageReplyMarkup", "deleteMessage", "editMessageCaption")
            and not (method == "editMessageText" and "business_connection_id" in params)
            and (not number("chat_id") or number("chat_id") != number("chat_id") or not number("message_id") >= 1)):
        bad("invalid chat or message")
    if method == "deleteMessages" and len(params) != 2:
        bad("invalid deletion parameters")
    if method == "answerCallbackQuery" and not params.get("callback_query_id"):
        bad("invalid or unsupported callback answer")
    if method in ("sendDocument", "sendPhoto", "sendVideo", "sendAudio", "sendVoice", "sendAnimation", "sendVideoNote", "sendSticker", "sendMediaGroup") and not number("chat_id") >= 1:
        bad("invalid chat")
    if method == "getFile" and len(params) != 1:
        bad("invalid file parameters")
    if (method in ("getChat", "getChatMember", "getChatMemberCount", "getChatAdministrators")
            and (not number("chat_id") or number("chat_id") != number("chat_id")
                 or len(params) != (2 if method == "getChatMember" else 1))):
        bad("invalid chat parameters")
    if (method in ("banChatMember", "unbanChatMember", "restrictChatMember", "promoteChatMember", "setChatPermissions")
            and (not number("chat_id") < 0 or method != "setChatPermissions" and not number("user_id") >= 1)):
        bad("invalid chat or user")
    if method in ("setChatTitle", "setChatDescription", "leaveChat") and not number("chat_id") < 0:
        bad("invalid group or channel ID")
    if method == "getBusinessConnection" and len(params) != 1:
        bad("invalid business connection parameters")
    if (method == "readBusinessMessage" and (not params.get("business_connection_id")
            or not number("chat_id") >= 1 or not number("message_id") >= 1 or len(params) != 3)):
        bad("invalid read parameters")
    if method == "deleteBusinessMessages" and len(params) != 2:
        bad("invalid business delete parameters")
    if method == "setMyCommands" and missing("commands"):
        bad("invalid or unsupported bot commands")
    if method == "createInvoiceLink" and missing("title", "description", "payload", "currency", "prices"):
        bad("invalid Stars invoice link")
    if method == "answerPreCheckoutQuery" and (not params.get("pre_checkout_query_id") or missing("ok")):
        bad("invalid checkout answer")
    if (method == "refundStarPayment" and (not number("user_id") >= 1
            or not params.get("telegram_payment_charge_id") or len(params) != 2)):
        bad("invalid refund parameters")
    if (method == "editUserStarSubscription" and (not number("user_id") >= 1
            or not params.get("telegram_payment_charge_id") or missing("is_canceled") or len(params) != 3)):
        bad("invalid subscription parameters")
