"""Business simulation for the local Python engine. Calls run under the engine lock."""
import time

from .engine import ApiError, bad, clone, integer, valid_text, set_text_entities
from .json_boundary import loads as load_wire_json

RIGHTS = {"can_reply", "can_read_messages", "can_delete_sent_messages", "can_delete_all_messages"}
WINDOW = 86400


def state(engine):
    return engine.state.setdefault("business", {
        "eligible": False, "owners": {}, "connections": {}, "chats": {},
        "messages": [], "reads": [], "clock": 0, "next_message": 0,
    })


def reconcile_shared_owners(root):
    """Restore account-wide Business Mode projections in existing snapshots."""
    partitions = root.partitions.values()
    enabled = {
        uid for partition in partitions
        for uid in partition.state.get("business", {}).get("owners", {})
        if partition.state["accounts"].get(uid, {}).get("shared_identity")
    }
    for partition in partitions:
        for uid in enabled:
            if partition.state["accounts"].get(uid, {}).get("shared_identity"):
                state(partition)["owners"][uid] = True


def fields(p, allowed, required=()):
    if not isinstance(p, dict) or set(p) - set(allowed) or set(required) - set(p):
        bad("invalid business parameters")


def boolean(value):
    if type(value) is not bool:
        bad("invalid business parameters")
    return value


def number(value):
    try:
        return integer(value)
    except ValueError:
        bad("invalid business parameters")


def now(b):
    return b["clock"] or int(time.time())


def connection(b, cid):
    for c in b["connections"].values():
        if c["id"] == cid:
            return c
    bad("business connection not found")


def chat_key(cid, uid):
    return cid + ":" + str(uid)


def queue_space(engine, count=1):
    allowed = engine.state["allowed_updates"]
    if (not allowed or "business_connection" in allowed) and len(engine.state["updates"]) + count > 10000:
        raise ApiError(429, "Sandbox update capacity reached")


def emit(engine, kind, value):
    if len(engine.state["updates"]) >= 10000:
        raise ApiError(429, "Sandbox update capacity reached")
    engine.enqueue(kind, value)


def disable(engine, b, ids):
    for uid in sorted(ids, key=int):
        c = b["connections"][str(uid)]
        c["is_enabled"] = False
        emit(engine, "business_connection", c)


def control(engine, verb, path, p):
    b = state(engine)
    accounts = engine.state["accounts"]
    if verb == "GET":
        if path == "/business/eligibility":
            return {"enabled": b["eligible"]}
        if path == "/business/accounts":
            return sorted(int(k) for k in b["owners"])
        if path == "/business/connections":
            return sorted(b["connections"].values(), key=lambda c: c["user_chat_id"])
        if path == "/business/chats":
            return sorted(b["chats"].values(), key=lambda c: (c["business_connection_id"], c["chat_id"]))
        if path == "/business/clock":
            return {"unix_time": now(b)}
        if path in ("/business/messages", "/business/reads"):
            fields(p, ["business_connection_id"], ["business_connection_id"])
            cid = connection(b, p["business_connection_id"])["id"]
            messages = [m for m in b["messages"] if m["business_connection_id"] == cid]
            return messages if path.endswith("messages") else sorted(m["message_id"] for m in messages if m["message_id"] in b["reads"])
        raise ApiError(404, "Unknown business control method")
    if verb != "POST":
        raise ApiError(405, "Method not allowed")
    if path == "/business/eligibility":
        fields(p, ["enabled"], ["enabled"])
        enabled = boolean(p["enabled"])
        ids = [uid for uid, c in b["connections"].items() if c["is_enabled"] and not enabled]
        queue_space(engine, len(ids))
        b["eligible"] = enabled
        disable(engine, b, ids)
        return {"enabled": enabled}
    if path == "/business/accounts":
        fields(p, ["user_id", "enabled"], ["user_id", "enabled"])
        uid, enabled = number(p["user_id"]), boolean(p["enabled"])
        if str(uid) not in accounts:
            bad("user not found")
        # Shared accounts project the owner switch into every linked partition.
        members = [engine]
        if accounts[str(uid)].get("shared_identity"):
            members += [e for e in engine.root.partitions.values() if e is not engine
                        and e.state["accounts"].get(str(uid), {}).get("shared_identity")]
        for member in members:
            other = state(member)
            if not enabled and other["connections"].get(str(uid), {}).get("is_enabled"):
                queue_space(member)
        for member in members:
            other = state(member)
            if enabled:
                other["owners"][str(uid)] = True
            else:
                other["owners"].pop(str(uid), None)
                if other["connections"].get(str(uid), {}).get("is_enabled"):
                    disable(member, other, [uid])
        return {"user_id": uid, "enabled": enabled}
    if path == "/business/connections":
        fields(p, ["user_id", "is_enabled", "rights"], ["user_id", "is_enabled"])
        uid, enabled = number(p["user_id"]), boolean(p["is_enabled"])
        if str(uid) not in accounts:
            bad("user not found")
        old = b["connections"].get(str(uid))
        if enabled and (not b["eligible"] or str(uid) not in b["owners"]):
            raise ApiError(403, "Forbidden: business connection not enabled by owner or bot")
        if not old and not enabled:
            bad("business connection not found")
        rights = p.get("rights")
        if rights is not None:
            fields(rights, RIGHTS)
            if any(type(v) is not bool for v in rights.values()):
                bad("invalid business rights")
            rights = {k: v for k, v in rights.items() if v}
        c = clone(old) if old else {
            "id": f"sandbox-business-{engine.state['bot']['id']}-{uid}",
            "user": clone(accounts[str(uid)]["user"]), "user_chat_id": uid,
            "date": int(time.time()), "rights": {},
        }
        c["is_enabled"] = enabled
        if rights is not None:
            c["rights"] = rights
        if c != old:
            queue_space(engine)
            b["connections"][str(uid)] = c
            emit(engine, "business_connection", c)
        return c
    if path == "/business/chats":
        fields(p, ["business_connection_id", "chat_id", "enabled"], ["business_connection_id", "chat_id", "enabled"])
        c = connection(b, p["business_connection_id"])
        uid, enabled = number(p["chat_id"]), boolean(p["enabled"])
        if str(uid) not in accounts or uid == c["user_chat_id"]:
            bad("business connection or chat not found")
        if enabled and not c["is_enabled"]:
            raise ApiError(403, "Forbidden: business connection disabled")
        key = chat_key(c["id"], uid)
        ch = b["chats"].get(key)
        if not ch:
            if not enabled:
                bad("business chat not selected")
            if len(b["chats"]) >= 10000:
                raise ApiError(429, "Sandbox business chat capacity reached")
            ch = {"business_connection_id": c["id"], "chat_id": uid, "enabled": False}
        if ch["enabled"] != enabled:
            ch.pop("last_incoming", None)
        ch["enabled"] = enabled
        b["chats"][key] = ch
        return ch
    if path == "/business/clock":
        fields(p, ["advance_seconds"], ["advance_seconds"])
        advance = number(p["advance_seconds"])
        if not 0 < advance <= 366 * WINDOW or now(b) + advance > 253402300799:
            bad("invalid business clock advance")
        b["clock"] = now(b) + advance
        return {"unix_time": b["clock"]}
    if path == "/business/messages":
        fields(p, ["business_connection_id", "chat_id", "text"], ["business_connection_id", "chat_id", "text"])
        if not valid_text(p["text"]):
            bad("invalid business message")
        c = connection(b, p["business_connection_id"])
        uid = number(p["chat_id"])
        peer = accounts.get(str(uid))
        if not peer or uid == c["user_chat_id"]:
            bad("business connection or chat not found")
        ch = b["chats"].get(chat_key(c["id"], uid), {})
        if not c["is_enabled"] or not ch.get("enabled"):
            raise ApiError(403, "Forbidden: business chat not accessible")
        capacity(engine, b, "business_message")
        b["clock"] = now(b)
        ch["last_incoming"] = b["clock"]
        b["next_message"] += 1
        m = {"message_id": b["next_message"], "from": clone(peer["user"]), "chat": engine.chat(peer),
             "date": b["clock"], "text": p["text"], "business_connection_id": c["id"]}
        set_text_entities(m, commands=True)
        b["messages"].append(m)
        emit(engine, "business_message", m)
        return m
    if path == "/business/edit":
        return edit(engine, b, p)
    if path == "/business/delete":
        return delete(engine, b, p, True)
    raise ApiError(404, "Unknown business control method")


def capacity(engine, b, kind):
    if len(b["messages"]) >= 10000:
        raise ApiError(429, "Sandbox business message capacity reached")
    allowed = engine.state["allowed_updates"]
    if (not allowed or kind in allowed) and len(engine.state["updates"]) >= 10000:
        raise ApiError(429, "Sandbox update capacity reached")


def active(b, c, uid, recent=False):
    ch = b["chats"].get(chat_key(c["id"], uid), {})
    last = ch.get("last_incoming", 0)
    return c["is_enabled"] and ch.get("enabled", False) and (
        not recent or last > 0 and 0 <= now(b) - last < WINDOW)


def find_message(b, cid, mid):
    for m in b["messages"]:
        if m["business_connection_id"] == cid and m["message_id"] == mid:
            return m
    bad("business message not found")


def edit(engine, b, p):
    keys = ["business_connection_id", "chat_id", "message_id", "text"]
    fields(p, keys, keys)
    c = connection(b, p["business_connection_id"])
    uid, mid = number(p["chat_id"]), number(p["message_id"])
    m = find_message(b, c["id"], mid)
    if m["chat"]["id"] != uid or not valid_text(p["text"]):
        bad("invalid business edit")
    if not active(b, c, uid) or "sender_business_bot" in m:
        raise ApiError(403, "Forbidden: business edit not permitted")
    if m["text"] == p["text"]:
        bad("message is not modified")
    allowed = engine.state["allowed_updates"]
    if (not allowed or "edited_business_message" in allowed) and len(engine.state["updates"]) >= 10000:
        raise ApiError(429, "Sandbox update capacity reached")
    m["text"], m["edit_date"] = p["text"], now(b)
    set_text_entities(m, commands=True)
    emit(engine, "edited_business_message", m)
    return m


def delete(engine, b, p, fixture):
    keys = ["business_connection_id", "message_ids"] + (["chat_id"] if fixture else [])
    fields(p, keys, keys)
    c = connection(b, p["business_connection_id"])
    ids = p["message_ids"]
    if isinstance(ids, str):
        from .json_boundary import loads
        try:
            ids = loads(ids)
        except ValueError:
            bad("invalid business delete parameters")
    if not isinstance(ids, list) or not 1 <= len(ids) <= 100 or any(type(i) is not int or i < 1 for i in ids) or len(set(ids)) != len(ids):
        bad("invalid business delete parameters")
    messages = [find_message(b, c["id"], i) for i in ids]
    chat = messages[0]["chat"]
    for m in messages:
        uid = m["chat"]["id"]
        sent = "sender_business_bot" in m
        rights = c["rights"]
        if uid != chat["id"] or fixture and number(p["chat_id"]) != uid:
            bad("messages must be from same chat")
        if not active(b, c, uid) or fixture and sent or not fixture and not (
                rights.get("can_delete_all_messages") or rights.get("can_delete_sent_messages") and sent):
            raise ApiError(403, "Forbidden: business delete not permitted")
        if not fixture and now(b) - m["date"] >= 48 * 3600:
            bad("business message cannot be deleted")
    allowed = engine.state["allowed_updates"]
    if fixture and (not allowed or "deleted_business_messages" in allowed) and len(engine.state["updates"]) >= 10000:
        raise ApiError(429, "Sandbox update capacity reached")
    b["messages"] = [m for m in b["messages"] if m["message_id"] not in ids]
    b["reads"] = [i for i in b["reads"] if i not in ids]
    if fixture:
        emit(engine, "deleted_business_messages", {"business_connection_id": c["id"], "chat": chat, "message_ids": ids})
    return True


def bot_method(engine, method, p):
    b = state(engine)
    if method == "getBusinessConnection":
        fields(p, ["business_connection_id"], ["business_connection_id"])
        return connection(b, p["business_connection_id"])
    if method == "deleteBusinessMessages":
        return delete(engine, b, p, False)
    if method == "readBusinessMessage":
        keys = ["business_connection_id", "chat_id", "message_id"]
        fields(p, keys, keys)
        c = connection(b, p["business_connection_id"])
        uid, mid = number(p["chat_id"]), number(p["message_id"])
        m = find_message(b, c["id"], mid)
        if m["chat"]["id"] != uid:
            bad("business message not found")
        if not c["rights"].get("can_read_messages") or not active(b, c, uid, True) or "sender_business_bot" in m:
            raise ApiError(403, "Forbidden: business read not permitted")
        if mid not in b["reads"]:
            b["reads"].append(mid)
        return True
    from .formatting import format_text, assign
    if method == "editMessageText":
        fields(p, ["business_connection_id", "chat_id", "message_id", "text", "parse_mode", "entities"],
               ["business_connection_id", "chat_id", "message_id", "text"])
        c = connection(b, p["business_connection_id"])
        uid, mid = number(p["chat_id"]), number(p["message_id"])
        m = find_message(b, c["id"], mid)
        if m["chat"]["id"] != uid:
            bad("business message not found")
        if not active(b, c, uid, True) or not c["rights"].get("can_reply") or "sender_business_bot" not in m:
            raise ApiError(403, "Forbidden: business edit not permitted")
        text, entities = format_text(p)
        if m["text"] == text and m.get("entities", []) == entities:
            bad("message is not modified")
        m["text"], m["edit_date"] = text, now(b)
        assign(m, entities)
        return m
    fields(p, ["business_connection_id", "chat_id", "text", "parse_mode", "entities", "reply_parameters"], ["business_connection_id", "chat_id", "text"])
    text, entities = format_text(p)
    c = connection(b, p["business_connection_id"])
    uid = number(p["chat_id"])
    peer = engine.state["accounts"].get(str(uid))
    if not peer or uid == c["user_chat_id"]:
        bad("invalid business message")
    if not c["rights"].get("can_reply") or not active(b, c, uid, True):
        raise ApiError(403, "Forbidden: business reply not permitted")
    if len(b["messages"]) >= 10000:
        raise ApiError(429, "Sandbox business message capacity reached")
    reply = None
    reply_parameters = p.get("reply_parameters")
    if "reply_parameters" in p:
        if isinstance(reply_parameters, str):
            try:
                reply_parameters = load_wire_json(reply_parameters)
            except ValueError:
                bad("invalid business reply parameters")
        if (not isinstance(reply_parameters, dict) or set(reply_parameters) - {"message_id", "allow_sending_without_reply"}
                or "message_id" not in reply_parameters
                or "allow_sending_without_reply" in reply_parameters and type(reply_parameters["allow_sending_without_reply"]) is not bool):
            bad("invalid business reply parameters")
        reply_id = number(reply_parameters["message_id"])
        if reply_id <= 0:
            bad("invalid business reply parameters")
        reply = next((message for message in b["messages"]
                      if message["business_connection_id"] == c["id"]
                      and message["chat"]["id"] == uid and message["message_id"] == reply_id), None)
        if reply is None and not reply_parameters.get("allow_sending_without_reply", False):
            bad("business message to reply not found")
    b["next_message"] += 1
    owner = engine.state["accounts"][str(c["user_chat_id"])]["user"]
    m = {"message_id": b["next_message"], "from": clone(owner), "chat": engine.chat(peer),
         "date": now(b), "text": text, "business_connection_id": c["id"],
         "sender_business_bot": clone(engine.state["bot"])}
    assign(m, entities)
    if reply is not None:
        m["reply_to_message"] = {key: clone(value) for key, value in reply.items() if key != "reply_to_message"}
    b["messages"].append(m)
    return m
