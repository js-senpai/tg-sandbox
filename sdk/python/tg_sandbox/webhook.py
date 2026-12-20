"""Explicitly authorized loopback webhook delivery."""
import http.client
import json
from .json_boundary import loads as load_wire_json
import re
import threading
import time
from urllib.parse import urlsplit

from .engine import ApiError, bad, clone
from .features import valid_local_url

KINDS = ["message", "callback_query", "business_connection", "business_message",
         "edited_business_message", "deleted_business_messages", "my_chat_member",
         "edited_message", "channel_post", "edited_channel_post", "pre_checkout_query",
         "poll", "poll_answer", "inline_query", "chat_member", "message_reaction", "message_reaction_count"]


def boolean(value):
    if type(value) is bool:
        return value
    if value in ("true", "1"):
        return True
    if value in ("false", "0"):
        return False
    bad("invalid webhook parameters")


def webhook_info(engine):
    run = engine.webhook
    info = {"url": run["url"] if run else "", "has_custom_certificate": False,
            "pending_update_count": len(engine.state["updates"]),
            "allowed_updates": [kind for kind in KINDS if (kind in engine.state["allowed_updates"]
                if engine.state["allowed_updates"] else kind not in ("chat_member", "message_reaction", "message_reaction_count"))]}
    if run:
        info.update(max_connections=1, ip_address="127.0.0.1")
        if run.get("error"):
            info.update(last_error_message=run["error"], last_error_date=run["error_date"])
    return info


def webhook_method(engine, method, p):
    if method == "deleteWebhook":
        if set(p) - {"drop_pending_updates"}:
            bad("invalid webhook parameters")
        drop = boolean(p.get("drop_pending_updates", False))
        stop(engine)
        if drop:
            engine.state["updates"].clear()
        return True
    if set(p) - {"url", "secret_token", "drop_pending_updates", "allowed_updates", "max_connections"}:
        bad("unsupported webhook parameter")
    url = p.get("url")
    secret = p.get("secret_token", "")
    allowed = p.get("allowed_updates")
    drop = boolean(p.get("drop_pending_updates", False))
    if isinstance(allowed, str):
        allowed = load_wire_json(allowed)
    if (not isinstance(url, str) or url and not valid_local_url(url)
            or not isinstance(secret, str) or secret and not re.fullmatch(r"[A-Za-z0-9_-]{1,256}", secret)
            or p.get("max_connections", 1) not in (1, "1")
            or allowed is not None and (not isinstance(allowed, list) or any(not isinstance(k, str) or not k for k in allowed))):
        bad("invalid or unsupported local webhook configuration")
    if not url:
        if set(p) - {"url", "drop_pending_updates"}:
            bad("unsupported empty webhook parameters")
        stop(engine)
        if drop:
            engine.state["updates"].clear()
        return True
    if url != engine.webhook_allowed:
        raise ApiError(403, "Forbidden: webhook destination is not authorized")
    if engine.polling:
        raise ApiError(409, "Conflict: polling or webhook delivery active")
    stop(engine)
    if allowed is not None:
        engine.state["allowed_updates"] = allowed
    if drop:
        engine.state["updates"].clear()
    run = {"url": url, "secret": secret, "stop": threading.Event(), "in_flight": False}
    engine.webhook = run
    threading.Thread(target=deliver, args=(engine, run), daemon=True).start()
    engine.changed.notify_all()
    return True


def stop(engine):
    if engine.webhook:
        if engine.webhook["in_flight"]:
            raise ApiError(409, "Conflict: webhook delivery active")
        engine.webhook["stop"].set()
        engine.webhook = None
        engine.changed.notify_all()


def deliver(engine, run):
    url = urlsplit(run["url"])
    delay = .25
    while not run["stop"].is_set():
        with engine.changed:
            while not engine.state["updates"] and not run["stop"].is_set() and not engine.closed:
                engine.changed.wait(.5)
            if engine.closed or run["stop"].is_set() or engine.webhook is not run:
                return
            update = clone(engine.state["updates"][0])
            run["in_flight"] = True
        problem = ""
        conn = http.client.HTTPConnection("127.0.0.1", url.port, timeout=3)
        try:
            headers = {"Content-Type": "application/json"}
            if run["secret"]:
                headers["X-Telegram-Bot-Api-Secret-Token"] = run["secret"]
            conn.request("POST", url.path, json.dumps(update).encode(), headers)
            response = conn.getresponse()
            if not 200 <= response.status < 300:
                problem = "Webhook returned HTTP " + str(response.status)
        except (OSError, http.client.HTTPException):
            problem = "Webhook connection or timeout failure"
        finally:
            conn.close()
        with engine.changed:
            run["in_flight"] = False
            if engine.webhook is not run or run["stop"].is_set():
                return
            if not problem:
                previous = clone(engine.state["updates"])
                if previous and previous[0]["update_id"] == update["update_id"]:
                    engine.state["updates"].pop(0)
                try:
                    engine._save()
                except Exception:
                    engine.state["updates"] = previous
                    run["error"] = "Webhook acknowledgement could not be saved; reopen database"
                    run["error_date"] = int(time.time())
                    return
                run.pop("error", None)
                delay = .25
                continue
            run["error"] = problem
            run["error_date"] = int(time.time())
        run["stop"].wait(delay)
        delay = min(delay * 2, 5)
