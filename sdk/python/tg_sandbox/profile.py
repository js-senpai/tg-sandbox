"""Bot profile and command settings shared by Studio and Bot API."""
import json
from .json_boundary import loads as load_wire_json
import re

from .engine import ApiError, bad

LIMITS = {"name": 64, "description": 512, "short_description": 120}
SCOPES = ("default", "all_private_chats")


def language(value):
    if not isinstance(value, str) or value and not re.fullmatch(r"[a-z]{2}", value):
        bad("invalid language")
    return value


def effective(engine, field, lang=""):
    values = engine.state["profile"]
    return values.get(field + ":" + lang, values.get(field + ":", engine.state["bot"]["first_name"] if field == "name" else ""))


def effective_bot(engine):
    return {**engine.state["bot"], "first_name": effective(engine, "name")}


def set_field(engine, field, lang, value):
    if not isinstance(value, str) or len(value) > LIMITS[field]:
        bad("invalid bot profile value")
    profile = engine.state["profile"]
    key = field + ":" + lang
    if value:
        if key not in profile and len(profile) >= 192:
            raise ApiError(429, "Sandbox bot profile settings capacity reached")
        profile[key] = value
    else:
        profile.pop(key, None)


def commands_key(p):
    scope = p.get("scope", {"type": "default"})
    if isinstance(scope, str):
        scope = load_wire_json(scope)
    if not isinstance(scope, dict) or set(scope) != {"type"} or scope["type"] not in SCOPES:
        bad("invalid or unsupported command scope or language")
    return scope["type"] + ":" + language(p.get("language_code", ""))


def command_list(value):
    if isinstance(value, str):
        value = load_wire_json(value)
    if not isinstance(value, list) or len(value) > 100:
        bad("invalid or unsupported bot commands")
    seen = set()
    for c in value:
        if (not isinstance(c, dict) or set(c) != {"command", "description"}
                or not isinstance(c["command"], str) or not re.fullmatch(r"[a-z0-9_]{1,32}", c["command"])
                or c["command"] in seen or not isinstance(c["description"], str) or not 1 <= len(c["description"]) <= 256):
            bad("invalid or unsupported bot commands")
        seen.add(c["command"])
    return value


def set_commands(engine, key, commands):
    lists = engine.state["commands"]
    if key not in lists and len(lists) >= 64:
        raise ApiError(429, "Sandbox command settings capacity reached")
    lists[key] = commands


def profile_bot(engine, method, p):
    if method.endswith("Commands"):
        allowed = {"scope", "language_code"} | ({"commands"} if method.startswith("set") else set())
        if set(p) - allowed:
            bad("unsupported command settings parameter")
        key = commands_key(p)
        if method.startswith("get"):
            return engine.state["commands"].get(key, [])
        if method.startswith("set"):
            set_commands(engine, key, command_list(p.get("commands")))
        else:
            engine.state["commands"].pop(key, None)
        return True
    field = {"Name": "name", "Description": "description", "ShortDescription": "short_description"}[method[5:] if method.startswith("set") else method[5:]]
    setting = method.startswith("set")
    if set(p) - ({"language_code", field} if setting else {"language_code"}):
        bad("unsupported bot profile parameter")
    lang = language(p.get("language_code", ""))
    if not setting:
        return {field: effective(engine, field, lang)}
    set_field(engine, field, lang, p.get(field, ""))
    return True


def profile_control(engine, verb, p):
    if verb != "POST" or set(p) - {"action", "language_code", "scope", "name", "description", "short_description", "commands"}:
        bad("invalid profile request")
    lang, scope = language(p.get("language_code", "")), p.get("scope") or "default"
    if scope not in SCOPES:
        bad("invalid command scope")
    key = scope + ":" + lang
    action = p.get("action")
    fields = set(p) & set(LIMITS)
    if action == "profile":
        if fields != set(LIMITS) or "commands" in p or any(not isinstance(p[f], str) or len(p[f]) > LIMITS[f] for f in fields):
            bad("invalid profile overrides")
        for f in fields:
            set_field(engine, f, lang, p[f])
    elif action == "commands":
        if fields or "commands" not in p:
            bad("invalid command list")
        set_commands(engine, key, command_list(p["commands"]))
    elif action in ("read", "delete_commands"):
        if fields or "commands" in p:
            bad("unexpected profile fields")
        if action == "delete_commands":
            engine.state["commands"].pop(key, None)
    else:
        bad("invalid profile action")
    bot = engine.state["bot"]
    return {"bot_id": bot["id"], "username": bot["username"], "language_code": lang, "scope": scope,
            **{f: engine.state["profile"].get(f + ":" + lang, "") for f in LIMITS},
            **{"effective_" + f: effective(engine, f, lang) for f in LIMITS},
            "commands": engine.state["commands"].get(key, [])}
