"""Local Mini App and webhook control fixtures."""
import hashlib
import hmac
import json
import re
import time
from urllib.parse import urlencode

from .engine import ApiError, bad, clone


def valid_local_url(url):
    if not isinstance(url, str) or len(url) > 2048:
        return False
    match = re.fullmatch(r"http://127\.0\.0\.1:([1-9][0-9]{0,4})(/[A-Za-z0-9._/-]*)", url)
    return bool(match and int(match[1]) <= 65535 and not any(p in (".", "..") for p in match[2].split("/")))


def webhook_allow(engine, verb, p):
    if verb == "GET":
        return {"url": engine.webhook_allowed}
    if verb != "POST":
        raise ApiError(405, "Method not allowed")
    if set(p) != {"url"} or not isinstance(p["url"], str) or p["url"] and not valid_local_url(p["url"]):
        bad("invalid local webhook destination")
    if getattr(engine, "webhook", None) and engine.webhook_allowed != p["url"]:
        raise ApiError(409, "Conflict: delete webhook before changing authorization")
    engine.webhook_allowed = p["url"]
    return {"url": engine.webhook_allowed}


def signed_data(engine, p):
    uid = p.get("user_id")
    date = p.get("auth_date", int(time.time()))
    start = p.get("start_param", "")
    if type(uid) is not int or uid <= 0 or type(date) is not int or not 1 <= date <= 253402300799 or not isinstance(start, str) or not re.fullmatch(r"[A-Za-z0-9_-]{0,512}", start):
        bad("invalid Mini App launch context")
    account = engine.state["accounts"].get(str(uid))
    if account is None:
        bad("virtual user not found")
    user = {k: v for k, v in account["user"].items() if k != "is_bot"}
    user_json = json.dumps(user, ensure_ascii=False, separators=(",", ":"))
    for char, escaped in (("&", "\\u0026"), ("<", "\\u003c"), (">", "\\u003e"), ("\u2028", "\\u2028"), ("\u2029", "\\u2029")):
        user_json = user_json.replace(char, escaped)
    values = {"auth_date": str(date), "user": user_json}
    if start:
        values["start_param"] = start
    secret = hmac.new(b"WebAppData", engine.token.encode(), hashlib.sha256).digest()
    data = "\n".join(k + "=" + values[k] for k in sorted(values))
    values["hash"] = hmac.new(secret, data.encode(), hashlib.sha256).hexdigest()
    return urlencode(sorted(values.items()))


def mini_app_control(engine, verb, path, p):
    if path == "allow":
        if verb == "GET":
            return {"url": engine.mini_app_allowed}
        if verb != "POST" or set(p) != {"url"} or not isinstance(p["url"], str) or p["url"] and not valid_local_url(p["url"]):
            bad("invalid local Mini App destination")
        engine.mini_app_allowed = p["url"]
        return {"url": p["url"]}
    if verb != "POST":
        raise ApiError(405, "Method not allowed")
    if path == "init-data":
        if set(p) - {"user_id", "auth_date", "start_param"}:
            bad("invalid Mini App launch context")
        return {"init_data": signed_data(engine, p)}
    if path == "launch":
        if set(p) - {"user_id", "url", "auth_date", "start_param", "platform", "color_scheme", "viewport_height", "viewport_width"} or not valid_local_url(p.get("url")):
            bad("invalid Mini App launch parameters")
        platform, scheme = p.get("platform", "web"), p.get("color_scheme", "light")
        height, width = p.get("viewport_height", 640), p.get("viewport_width", 390)
        if platform not in ("web", "ios", "android", "tdesktop", "macos"):
            bad("unsupported Mini App platform")
        if scheme not in ("light", "dark") or any(type(v) is not int or not 1 <= v <= 4096 for v in (height, width)):
            bad("invalid Mini App viewport or color scheme")
    if not engine.mini_app_allowed or p.get("url") != engine.mini_app_allowed:
        raise ApiError(403, "Forbidden: Mini App destination is not authorized")
    if path == "launch":
        theme = ({"bg_color": "#17212b", "text_color": "#ffffff", "hint_color": "#8b9bab", "link_color": "#64b5ef", "button_color": "#2481cc", "button_text_color": "#ffffff", "secondary_bg_color": "#232e3c"}
                 if scheme == "dark" else
                 {"bg_color": "#ffffff", "text_color": "#17212b", "hint_color": "#64748b", "link_color": "#1677bd", "button_color": "#2481cc", "button_text_color": "#ffffff", "secondary_bg_color": "#f1f5f9"})
        return {"url": p["url"], "init_data": signed_data(engine, p), "platform": platform,
                "color_scheme": scheme, "theme_params": theme, "viewport_height": height, "viewport_width": width}
    uid = p.get("user_id")
    account = engine.state["accounts"].get(str(uid)) if type(uid) is int else None
    if not account:
        bad("virtual user not found")
    if account["blocked"]:
        raise ApiError(403, "Forbidden: virtual user has blocked bot")
    if path == "data":
        data, button = p.get("data"), p.get("button_text")
        if not isinstance(data, str) or not 1 <= len(data.encode()) <= 4096 or not isinstance(button, str) or not button.strip() or len(button) > 64:
            bad("invalid Web App data fixture")
        account["started"] = True
        msg = engine.message(account["user"], engine.chat(account), "")
        msg.pop("text", None)
        msg["web_app_data"] = {"data": data, "button_text": button}
        engine.enqueue("message", msg)
        return msg
    if path == "storage":
        op, key, value, keys = (p.get(k) for k in ("operation", "key", "value", "keys"))
        valid_key = lambda k: isinstance(k, str) and bool(re.fullmatch(r"[A-Za-z0-9_-]{1,128}", k))
        valid_keys = isinstance(keys, list) and 1 <= len(keys) <= 128 and all(valid_key(k) for k in keys) and len(set(keys)) == len(keys)
        if not ((op == "set" and valid_key(key) and isinstance(value, str) and len(value) <= 4096 and keys is None)
                or (op in ("get", "remove") and key is None and value is None and valid_keys)
                or (op == "get_keys" and key is None and value is None and keys is None)):
            bad("invalid CloudStorage operation")
        storage = engine.state["cloud_storage"]
        items = storage.get(str(uid), {})
        if op == "get":
            return {k: items[k] for k in keys if k in items}
        if op == "get_keys":
            return sorted(items)
        if op == "remove":
            for k in keys:
                items.pop(k, None)
            if not items:
                storage.pop(str(uid), None)
            return True
        if key not in items and len(items) >= 1024:
            raise ApiError(429, "Sandbox CloudStorage key capacity reached")
        size = sum(len(k.encode()) + len(v.encode()) for m in storage.values() for k, v in m.items())
        size += len(key.encode()) + len(value.encode()) - (len(key.encode()) + len(items[key].encode()) if key in items else 0)
        if size > 1 << 20:
            raise ApiError(429, "Sandbox CloudStorage byte capacity reached")
        storage.setdefault(str(uid), {})[key] = value
        return True
    raise ApiError(404, "Unknown control method")
