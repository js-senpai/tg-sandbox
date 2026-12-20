"""Bounded diagnostic metadata. Request content and credentials are never retained."""
import json
import time

METHODS = frozenset("""
getMe getUpdates sendPoll stopPoll setMessageReaction answerInlineQuery getWebhookInfo setWebhook deleteWebhook sendMessage editMessageText
editMessageReplyMarkup deleteMessage deleteMessages answerCallbackQuery sendDocument
sendPhoto sendVideo sendAudio sendVoice sendAnimation sendVideoNote sendSticker sendMediaGroup editMessageCaption getFile getChat getChatMember
getChatMemberCount getChatAdministrators banChatMember unbanChatMember restrictChatMember
promoteChatMember setChatPermissions setChatTitle setChatDescription leaveChat
getBusinessConnection readBusinessMessage deleteBusinessMessages setMyName getMyName
setMyDescription getMyDescription setMyShortDescription getMyShortDescription
setMyCommands getMyCommands deleteMyCommands createInvoiceLink sendInvoice
answerPreCheckoutQuery getMyStarBalance refundStarPayment getStarTransactions editUserStarSubscription
sendChatAction sendLocation sendContact sendVenue forwardMessage copyMessage forwardMessages copyMessages
""".split())


_CANONICAL_METHODS = {name.lower(): name for name in METHODS}


def canonical_method(name):
    return _CANONICAL_METHODS.get(name.lower(), name)


def record(engine, method, verb, headers, started, status, fault, result):
    media = headers.get("Content-Type", "").split(";", 1)[0]
    fmt = {"application/json": "json", "application/x-www-form-urlencoded": "form",
           "multipart/form-data": "multipart", "": "unspecified"}.get(media, "other")
    try:
        length = int(headers.get("Content-Length", "-1"))
    except ValueError:
        length = -1
    engine.trace_seq += 1
    entry = {"id": engine.trace_seq, "method": method if method in METHODS else "unknown",
             "http_method": verb, "started_at_ms": int(started * 1000),
             "duration_ms": int((time.time() - started) * 1000), "http_status": status,
             "request_bytes": length, "response_bytes": len(json.dumps({"ok": True, "result": result}, ensure_ascii=False).encode()) if status == 200 else 0,
             "format": fmt, "cancelled": False}
    if fault:
        entry["fault"] = fault["kind"]
        if fault.get("retry_after"):
            entry["retry_after"] = fault["retry_after"]
    engine.traces.append(entry)
    del engine.traces[:-256]
