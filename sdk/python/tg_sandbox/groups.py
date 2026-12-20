"""Local group and channel fixtures, including shared bot projections."""
import copy
from .json_boundary import loads as load_wire_json
import re
import time
from contextlib import contextmanager

from .engine import ApiError, bad, integer, valid_text, set_text_entities


GROUP_BOT_METHODS = frozenset({
    "getChat", "getChatMember", "getChatMemberCount", "getChatAdministrators",
    "banChatMember", "unbanChatMember", "restrictChatMember", "promoteChatMember",
    "setChatPermissions", "setChatTitle", "setChatDescription", "leaveChat",
})
_RIGHTS = ("can_change_info", "can_post_messages", "can_edit_messages",
           "can_delete_messages", "can_restrict_members", "can_promote_members", "can_pin_messages")
_PERMISSIONS = ("can_send_audios", "can_send_documents", "can_send_photos", "can_send_videos",
                "can_send_video_notes", "can_send_voice_notes", "can_send_polls",
                "can_send_other_messages", "can_add_web_page_previews", "can_react_to_messages",
                "can_edit_tag", "can_change_info", "can_invite_users", "can_pin_messages", "can_manage_topics")
_ADMIN = ("can_delete_messages", "can_manage_video_chats", "can_restrict_members",
          "can_promote_members", "can_change_info", "can_invite_users", "can_post_stories",
          "can_edit_stories", "can_delete_stories", "can_send_welcome_messages",
          "can_pin_messages", "can_manage_topics")


def error(code, message):
    raise ApiError(code, message)


def number(value, default=0):
    try:
        return integer(value)
    except (ValueError, TypeError):
        if value is None:
            return default
        bad("invalid integer")


def flag(value):
    if type(value) is bool:
        return value
    if value in ("true", "1"):
        return True
    if value in ("false", "0", None):
        return False
    bad("invalid flag")


def permissions(text):
    return {"can_send_messages": text, **dict.fromkeys(_PERMISSIONS, False)}


def present(member):
    return member.get("status") in ("creator", "administrator", "member", "restricted")


def can_send(group, member):
    if group["chat"]["type"] == "channel":
        return member.get("status") == "creator" or (
            member.get("status") == "administrator" and member.get("rights", {}).get("can_post_messages", False))
    return present(member) and member.get("can_send_messages", False) and (
        not group.get("messages_disabled", False) or member.get("status") in ("creator", "administrator"))


def groups(engine):
    return engine.state.setdefault("groups", {})


def linked(engine, gid):
    return [e for e in engine.root.partitions.values() if str(gid) in groups(e)]


def bot_id(engine):
    return engine.state["bot"]["id"]


def user(engine, uid):
    bot = engine.root.partitions.get(uid)
    if bot:
        return bot.state["bot"]
    account = engine.state["accounts"].get(str(uid))
    if account:
        return account["user"]
    bad("user not found")


@contextmanager
def transaction(engine, persist=True):
    """Restore every partition when a shared update or persistence fails."""
    with engine.root.lock:
        partitions = list(engine.root.partitions.values())
        before = [copy.deepcopy(e.state) for e in partitions]
        try:
            yield
            if persist:
                engine.root._save()
        except BaseException as exc:
            for e, state in zip(partitions, before):
                e.state = state
            if isinstance(exc, Exception) and not isinstance(exc, ApiError):
                raise ApiError(503, "Sandbox persistence failed") from exc
            raise


def wire_member(engine, group, uid):
    member = group["members"].get(str(uid), {"status": "left"})
    status = member["status"]
    out = {"status": status, "user": copy.deepcopy(user(engine, uid))}
    if status in ("creator", "administrator"):
        out["is_anonymous"] = False
    if status == "administrator":
        out.update(dict.fromkeys(_ADMIN, False))
        out.update(can_be_edited=member.get("promoted_by") == bot_id(engine), can_manage_chat=True)
        out.update({key: bool(member.get("rights", {}).get(key)) for key in _RIGHTS})
        if group["chat"]["type"] != "channel":
            out.pop("can_post_messages", None)
            out.pop("can_edit_messages", None)
    if status == "kicked":
        out["until_date"] = 0
    if status == "restricted":
        out.update(is_member=True, until_date=0, **permissions(member.get("can_send_messages", False)))
    return out


def emit(engine, group, uid, old, new, actor):
    if old.get("status", "left") == new["status"] and old.get("rights", {}) == new.get("rights", {}):
        return
    kind = "my_chat_member" if uid == bot_id(engine) else "chat_member"
    allowed = engine.state.get("allowed_updates", [])
    if (allowed and kind not in allowed) or (kind == "chat_member" and not allowed):
        return
    if kind == "chat_member" and group["members"].get(str(bot_id(engine)), {}).get("status") != "administrator":
        return
    event = {"chat": copy.deepcopy(group["chat"]), "from": copy.deepcopy(actor),
             "date": int(time.time()), "old_chat_member": wire_member(engine, {**group, "members": {**group["members"], str(uid): old or {"status": "left"}}}, uid),
             "new_chat_member": wire_member(engine, group, uid)}
    if len(engine.state["updates"]) >= 10000:
        error(429, "Sandbox update capacity reached")
    engine.enqueue(kind, event)


def change_member(engine, gid, uid, next_member, actor):
    group = groups(engine).get(str(gid))
    if not group:
        error(404, "Sandbox group not found")
    if uid == group["owner_id"]:
        bad("group owner is immutable")
    if group["chat"]["type"] != "channel" and any(next_member.get("rights", {}).get(k) for k in _RIGHTS[1:3]):
        bad("channel rights require channel")
    peers = linked(engine, gid)
    other = engine.root.partitions.get(uid)
    if other:
        if str(gid) not in groups(other):
            error(409, "Sandbox bot must attach to group first")
    else:
        user(engine, uid)
        if len(peers) > 1:
            accounts = [e.state["accounts"].get(str(uid)) for e in peers]
            if uid == 100001 or any(not a or not a.get("shared_identity") for a in accounts) or any(a["user"] != accounts[0]["user"] for a in accounts):
                error(409, "Sandbox shared group requires linked user identity")
    next_member = copy.deepcopy(next_member)
    next_member["rights"] = {key: value for key, value in next_member.get("rights", {}).items() if value}
    old = group["members"].get(str(uid), {"status": "left"})
    if old == next_member:
        return copy.deepcopy(group)
    updated = copy.deepcopy(group)
    updated["members"][str(uid)] = next_member
    for e in peers:
        groups(e)[str(gid)] = copy.deepcopy(updated)
        emit(e, updated, uid, old, next_member, actor)
    return copy.deepcopy(updated)


def group_control(engine, verb, path, p):
    with transaction(engine, verb == "POST"):
        if path == "/groups/privacy":
            if verb == "GET":
                return {"enabled": engine.state.get("group_privacy", False)}
            if verb != "POST" or set(p) != {"enabled"} or type(p["enabled"]) is not bool:
                bad("invalid group privacy setting")
            engine.state["group_privacy"] = p["enabled"]
            return {"enabled": p["enabled"]}
        if path == "/groups":
            if verb == "GET":
                return sorted(copy.deepcopy(list(groups(engine).values())), key=lambda g: g["chat"]["id"])
            if verb != "POST":
                error(405, "Method not allowed")
            title, kind, owner = p.get("title"), p.get("type"), number(p.get("owner_id"))
            if set(p) != {"title", "type", "owner_id"} or not isinstance(title, str) or not title.strip() or len(title) > 128 or kind not in ("group", "supergroup", "channel"):
                bad("invalid group")
            if str(owner) not in engine.state["accounts"]:
                bad("owner not found")
            seq = engine.state.get("next_group", 0) + 1
            if seq > 100 or len(groups(engine)) >= 100:
                error(429, "Sandbox group capacity reached")
            gid = -bot_id(engine) * 1000 - seq - (1000000000000 if kind != "group" else 0)
            group = {"chat": {"id": gid, "type": kind, "title": title}, "owner_id": owner,
                     "members": {str(owner): {"status": "creator", "can_send_messages": True, "rights": {}},
                                 str(bot_id(engine)): {"status": "member", "can_send_messages": True, "rights": {}}}}
            engine.state["next_group"] = seq
            groups(engine)[str(gid)] = group
            return copy.deepcopy(group)
        match = re.fullmatch(r"/groups/(-[0-9]+)(?:/(members|messages|edit|attach))?", path)
        if not match:
            error(404, "Unknown group control method")
        gid, action = int(match[1]), match[2]
        group = groups(engine).get(str(gid))
        if not group:
            error(404, "Sandbox group not found")
        if action is None and verb == "GET":
            return copy.deepcopy(group)
        if verb != "POST" or action is None:
            error(405, "Method not allowed")
        if action == "members":
            uid, status = number(p.get("user_id")), p.get("status")
            if set(p) - {"user_id", "status", "can_send_messages", "rights"} or status not in ("member", "administrator", "left"):
                bad("invalid membership")
            can = p.get("can_send_messages", status != "left")
            rights = p.get("rights", {})
            if type(can) is not bool or status == "administrator" and not can or status == "left" and can or not isinstance(rights, dict) or set(rights) - set(_RIGHTS) or any(type(v) is not bool for v in rights.values()) or rights and status != "administrator":
                bad("invalid membership permissions")
            member = {"status": status, "can_send_messages": can}
            if rights:
                member["rights"] = rights
            return change_member(engine, gid, uid, member, user(engine, group["owner_id"]))
        if action == "attach":
            target_id = number(p.get("bot_id"))
            target = engine.root.partitions.get(target_id)
            if set(p) != {"bot_id"} or target_id == bot_id(engine) or not target:
                bad("invalid target bot")
            if str(gid) in groups(target):
                return copy.deepcopy(groups(target)[str(gid)])
            for uid in map(int, group["members"]):
                if uid in engine.root.partitions:
                    continue
                a, b = engine.state["accounts"].get(str(uid)), target.state["accounts"].get(str(uid))
                if uid == 100001 or not a or not b or not a.get("shared_identity") or not b.get("shared_identity") or a["user"] != b["user"]:
                    error(409, "Sandbox group requires explicitly shared users attached to target bot")
            history = [m for m in engine.state["messages"] if m["chat"]["id"] == gid]
            if len(groups(target)) >= 100 or len(target.state["messages"]) + len(history) > 10000:
                error(429, "Sandbox group or history capacity reached")
            updated = copy.deepcopy(group)
            updated["members"][str(target_id)] = {"status": "member", "can_send_messages": True, "rights": {}}
            peers = linked(engine, gid)
            for e in peers:
                groups(e)[str(gid)] = copy.deepcopy(updated)
            groups(target)[str(gid)] = copy.deepcopy(updated)
            target.state["messages"].extend(copy.deepcopy(history))
            target.state["next_message"] = max([target.state["next_message"]] + [m["message_id"] for m in history])
            for e in [*peers, target]:
                emit(e, updated, target_id, {"status": "left"}, updated["members"][str(target_id)], engine.state["bot"])
            return updated
        if action == "messages":
            if set(p) - {"user_id", "text", "reply_to_message_id"} or not valid_text(p.get("text")):
                bad("invalid group message")
            return group_message(engine, gid, number(p.get("user_id")), p["text"],
                                 number(p.get("reply_to_message_id")), incoming=True)
        if action == "edit":
            if set(p) != {"user_id", "message_id", "text"} or not valid_text(p.get("text")):
                bad("invalid group edit")
            return edit_message(engine, gid, number(p["message_id"]), number(p["user_id"]), p["text"], True)
        error(404, "Unknown group control method")


def text_visible(engine, group, text, reply=None):
    member = group["members"].get(str(bot_id(engine)), {})
    if not engine.state.get("group_privacy") or member.get("status") == "administrator":
        return True
    if reply and reply.get("from", {}).get("id") == bot_id(engine) and reply["from"].get("is_bot"):
        return True
    command = re.match(r"^/[A-Za-z0-9_]{1,32}(@[A-Za-z0-9_]{1,32})?(?:\s|$)", text)
    return bool(command and (not command[1] or command[1].lower() == "@" + engine.state["bot"]["username"].lower()))


def group_message(engine, gid, uid, text, reply_id=0, incoming=False, allow_missing=False, entities=None):
    group = groups(engine).get(str(gid))
    if not group:
        error(404 if incoming else 400, "Sandbox group not found" if incoming else "Bad Request: chat not found")
    if incoming:
        account = engine.state["accounts"].get(str(uid))
        if not account:
            bad("user not found")
        sender = account["user"]
    else:
        sender = engine.state["bot"]
    if not can_send(group, group["members"].get(str(uid), {})):
        error(403, "Forbidden: group member cannot send")
    if group["chat"]["type"] == "channel" and reply_id:
        bad("channel replies not implemented")
    reply = None
    if reply_id:
        reply = next((m for m in engine.state["messages"] if m["chat"]["id"] == gid and m["message_id"] == reply_id), None)
        if not reply and not allow_missing:
            bad("message to reply not found")
        if reply:
            reply = copy.deepcopy(reply)
            reply.pop("reply_to_message", None)
    peers = linked(engine, gid)
    if any(len(e.state["messages"]) >= 10000 for e in peers):
        error(429, "Sandbox capacity reached")
    engine.state["next_message"] = max(e.state["next_message"] for e in peers)
    msg = engine.message(sender, group["chat"], text)
    if reply:
        msg["reply_to_message"] = reply
    channel = group["chat"]["type"] == "channel"
    if channel:
        msg.pop("from", None)
        set_text_entities(msg)
        msg["sender_chat"] = copy.deepcopy(group["chat"])
    if entities is not None:
        from .formatting import assign
        assign(msg, entities)
    for e in peers:
        if e is not engine:
            e.state["next_message"] = msg["message_id"]
            e.state["messages"].append(copy.deepcopy(msg))
        member = group["members"].get(str(bot_id(e)), {})
        allowed = e.state.get("allowed_updates", [])
        visible = text_visible(e, group, text, reply)
        if incoming and present(member) and (channel or visible):
            kind = "channel_post" if channel else "message"
            if (not allowed or kind in allowed) and len(e.state["updates"]) >= 10000:
                error(429, "Sandbox capacity reached")
            e.enqueue(kind, msg)
    return copy.deepcopy(msg)


def edit_message(engine, gid, mid, uid, text, incoming, entities=None):
    group = groups(engine).get(str(gid))
    if not group:
        bad("chat not found")
    original = next((m for m in engine.state["messages"] if m["chat"]["id"] == gid and m["message_id"] == mid), None)
    if not original:
        bad("message not found")
    member = group["members"].get(str(uid), {})
    if group["chat"]["type"] == "channel":
        if incoming and str(uid) not in engine.state["accounts"]:
            bad("unknown publisher")
        allowed = incoming and member.get("status") == "creator" or member.get("status") == "administrator" and member.get("rights", {}).get("can_edit_messages")
    else:
        sender = original.get("from", {})
        allowed = sender.get("id") == uid and bool(sender.get("is_bot")) != incoming and can_send(group, member)
    if not allowed:
        error(403, "Forbidden: group edit not permitted")
    updated = copy.deepcopy(original)
    updated.update(text=text, edit_date=int(time.time()))
    set_text_entities(updated, commands=incoming and group["chat"]["type"] != "channel")
    if entities is not None:
        from .formatting import assign
        assign(updated, entities)
    if original.get("text") == text and original.get("entities") == updated.get("entities"):
        bad("unsupported or unchanged text")
    for e in linked(engine, gid):
        index = next((i for i, m in enumerate(e.state["messages"]) if m["chat"]["id"] == gid and m["message_id"] == mid), None)
        if index is None:
            error(503, "Sandbox group history inconsistent")
        e.state["messages"][index] = copy.deepcopy(updated)
        bot_member = group["members"].get(str(bot_id(e)), {})
        channel = group["chat"]["type"] == "channel"
        if incoming and present(bot_member) and (channel or text_visible(e, group, text, updated.get("reply_to_message"))):
            kind = "edited_channel_post" if channel else "edited_message"
            allowed_updates = e.state.get("allowed_updates", [])
            if (not allowed_updates or kind in allowed_updates) and len(e.state["updates"]) >= 10000:
                error(429, "Sandbox update capacity reached")
            e.enqueue(kind, updated)
    return updated


def initial_state():
    return {"groups": {}, "next_group": 0, "group_privacy": False}


def group_bot(engine, method, p):
    with transaction(engine, method not in ("getChat", "getChatMember", "getChatMemberCount", "getChatAdministrators")):
        gid = number(p.get("chat_id"))
        if method == "deleteMessages" and gid > 0:
            if set(p) != {"chat_id", "message_ids"}:
                bad("invalid deletion parameters")
            ids = p["message_ids"]
            if isinstance(ids, str):
                try:
                    ids = load_wire_json(ids)
                except ValueError:
                    bad("invalid message IDs")
            if not isinstance(ids, list) or not 1 <= len(ids) <= 100:
                bad("invalid message IDs")
            ids = [number(value) for value in ids]
            if min(ids) <= 0 or len(ids) != len(set(ids)):
                bad("invalid message IDs")
            account = engine.state["accounts"].get(str(gid))
            if not account or not account.get("started"):
                bad("chat not found")
            matches = [next((m for m in engine.state["messages"]
                             if m["chat"]["id"] == gid and m["message_id"] == mid), None)
                       for mid in ids]
            if any(message is None for message in matches):
                bad("message to delete not found")
            if any(int(time.time()) - message["date"] >= 48 * 3600 for message in matches):
                bad("message cannot be deleted")
            selected = set(ids)
            engine.state["messages"] = [m for m in engine.state["messages"]
                                         if m["chat"]["id"] != gid or m["message_id"] not in selected]
            return True
        if method == "getChat" and gid > 0:
            if set(p) != {"chat_id"}:
                bad("invalid chat parameters")
            account = engine.state["accounts"].get(str(gid))
            if account and account.get("started") and not account.get("blocked"):
                return engine.chat(account)
            bad("chat not found")
        group = groups(engine).get(str(gid))
        if not group:
            bad("chat not found")
        actor_id = bot_id(engine)
        actor = group["members"].get(str(actor_id), {})
        kind = group["chat"]["type"]
        if method == "sendMessage":
            if set(p) - {"chat_id", "text", "reply_parameters", "reply_to_message_id", "allow_sending_without_reply", "parse_mode", "entities"}:
                bad("invalid or unsupported group message")
            reply = p.get("reply_parameters", {})
            if isinstance(reply, str):
                try:
                    reply = load_wire_json(reply)
                except ValueError:
                    bad("invalid reply parameters")
            if not isinstance(reply, dict) or set(reply) - {"message_id", "allow_sending_without_reply"}:
                bad("invalid reply parameters")
            mid = number(reply.get("message_id", p.get("reply_to_message_id")))
            if mid < 0 or "reply_parameters" in p and "reply_to_message_id" in p:
                bad("invalid reply parameters")
            allow = flag(reply.get("allow_sending_without_reply", p.get("allow_sending_without_reply")))
            from .formatting import format_text
            text, entities = format_text(p)
            return group_message(engine, gid, actor_id, text, mid, allow_missing=allow, entities=entities)
        if method == "editMessageText":
            if set(p) - {"chat_id", "message_id", "text", "parse_mode", "entities"}:
                bad("invalid edit parameters")
            from .formatting import format_text
            text, entities = format_text(p)
            return edit_message(engine, gid, number(p["message_id"]), actor_id, text, False, entities=entities)
        if method in ("deleteMessage", "deleteMessages"):
            if method == "deleteMessage":
                if set(p) != {"chat_id", "message_id"}:
                    bad("invalid deletion parameters")
                ids = [number(p["message_id"])]
            else:
                if set(p) != {"chat_id", "message_ids"}:
                    bad("invalid deletion parameters")
                ids = p["message_ids"]
                if isinstance(ids, str):
                    try:
                        ids = load_wire_json(ids)
                    except ValueError:
                        bad("invalid group message IDs")
                if not isinstance(ids, list):
                    bad("invalid group message IDs")
                ids = [number(i) for i in ids]
            if not 1 <= len(ids) <= 100 or min(ids) <= 0 or len(ids) != len(set(ids)):
                bad("invalid group message IDs")
            if not present(actor):
                error(403, "Forbidden: bot is not a group member")
            admin = actor.get("status") == "administrator" and actor.get("rights", {}).get("can_delete_messages")
            if kind == "channel" and not admin:
                error(403, "Forbidden: channel deletion requires administrator right")
            peers = linked(engine, gid)
            for mid in ids:
                for e in peers:
                    m = next((m for m in e.state["messages"] if m["chat"]["id"] == gid and m["message_id"] == mid), None)
                    if not m:
                        bad("message not found")
                    if not admin and not (m.get("from", {}).get("is_bot") and m["from"]["id"] == actor_id):
                        error(403, "Forbidden: cannot delete this group message")
                    if time.time() - m["date"] >= 48 * 3600:
                        bad("message cannot be deleted")
            for e in peers:
                e.state["messages"] = [m for m in e.state["messages"] if m["chat"]["id"] != gid or m["message_id"] not in ids]
            return True
        if method in ("getChat", "getChatMember", "getChatMemberCount", "getChatAdministrators"):
            expected = {"chat_id", "user_id"} if method == "getChatMember" else {"chat_id"}
            if set(p) != expected:
                bad("invalid chat parameters")
            if not present(actor):
                error(403, "Forbidden: bot is not a group member")
            if method == "getChat":
                result = copy.deepcopy(group["chat"])
                if group.get("description"):
                    result["description"] = group["description"]
                if kind != "channel":
                    result["permissions"] = permissions(not group.get("messages_disabled", False))
                return result
            if method == "getChatMemberCount":
                return sum(present(m) for m in group["members"].values())
            if method == "getChatMember":
                uid = number(p.get("user_id"))
                if uid <= 0 or uid in engine.root.partitions and str(uid) not in group["members"]:
                    bad("user not found")
                return wire_member(engine, group, uid)
            return [wire_member(engine, group, int(uid)) for uid, m in sorted(group["members"].items(), key=lambda x: int(x[0]))
                    if int(uid) not in engine.root.partitions and m["status"] in ("creator", "administrator")]
        if method in ("setChatTitle", "setChatDescription", "leaveChat"):
            expected = {"chat_id"} | ({"title"} if method == "setChatTitle" else {"description"} if method == "setChatDescription" else set())
            if set(p) - expected:
                bad("unsupported chat parameter")
            if method == "leaveChat":
                if actor.get("status") == "left":
                    return True
                if not present(actor):
                    error(403, "Forbidden: bot is not a member")
                change_member(engine, gid, actor_id, {"status": "left", "can_send_messages": False}, engine.state["bot"])
                return True
            value = p.get("title") if method == "setChatTitle" else p.get("description", "")
            if not isinstance(value, str) or len(value) > (128 if method == "setChatTitle" else 255) or method == "setChatTitle" and not value.strip():
                bad("invalid chat title or description")
            if actor.get("status") != "administrator" or not actor.get("rights", {}).get("can_change_info"):
                error(403, "Forbidden: insufficient chat administration rights")
            for e in linked(engine, gid):
                target = groups(e)[str(gid)]
                if method == "setChatTitle":
                    target["chat"]["title"] = value
                else:
                    target["description"] = value
            return True
        if method not in GROUP_BOT_METHODS:
            error(404, "Not Found: method not implemented")
        allowed = {"chat_id", "user_id"} if method != "setChatPermissions" else {"chat_id"}
        allowed |= {
            "banChatMember": {"until_date"}, "unbanChatMember": {"only_if_banned"},
            "restrictChatMember": {"permissions", "until_date", "use_independent_chat_permissions"},
            "setChatPermissions": {"permissions", "use_independent_chat_permissions"},
            "promoteChatMember": set(_RIGHTS),
        }.get(method, set())
        if set(p) - allowed:
            bad("invalid group parameters")
        uid = number(p.get("user_id"))
        if number(p.get("until_date")) != 0:
            bad("only permanent moderation is supported")
        if actor.get("status") != "administrator" or not actor.get("rights", {}).get("can_promote_members" if method == "promoteChatMember" else "can_restrict_members"):
            error(403, "Forbidden: insufficient group administration rights")
        if kind == "channel" and method in ("setChatPermissions", "restrictChatMember") or method == "restrictChatMember" and kind != "supergroup" or method == "promoteChatMember" and kind not in ("supergroup", "channel"):
            bad("unsupported group moderation method")
        if method in ("restrictChatMember", "setChatPermissions"):
            perm = p.get("permissions")
            if isinstance(perm, str):
                try:
                    perm = load_wire_json(perm)
                except ValueError:
                    bad("invalid permissions")
            if not isinstance(perm, dict) or set(perm) != {"can_send_messages"}:
                bad("only can_send_messages permission is supported")
            permitted = flag(perm["can_send_messages"])
            flag(p.get("use_independent_chat_permissions"))
        if method == "setChatPermissions":
            for e in linked(engine, gid):
                groups(e)[str(gid)]["messages_disabled"] = not permitted
            return True
        if uid == group["owner_id"] or uid in engine.root.partitions:
            error(403, "Forbidden: protected moderation target")
        old = group["members"].get(str(uid))
        if not old:
            bad("group member not found")
        if old["status"] == "administrator" and (method != "promoteChatMember" or old.get("promoted_by") != actor_id):
            error(403, "Forbidden: protected administrator")
        if method == "banChatMember":
            new = {"status": "kicked", "can_send_messages": False}
        elif method == "unbanChatMember":
            if old["status"] != "kicked" and flag(p.get("only_if_banned")):
                return True
            new = {"status": "left", "can_send_messages": False}
        elif method == "restrictChatMember":
            if not present(old):
                bad("user is not a member")
            new = {"status": "member" if permitted else "restricted", "can_send_messages": permitted}
        elif method == "promoteChatMember":
            if not present(old):
                bad("user is not a member")
            rights = {k: flag(p.get(k)) for k in _RIGHTS}
            if kind != "channel" and (rights["can_post_messages"] or rights["can_edit_messages"]):
                bad("channel rights require channel")
            if any(v and not actor.get("rights", {}).get(k) for k, v in rights.items()):
                error(403, "Forbidden: cannot grant unowned rights")
            new = ({"status": "administrator", "can_send_messages": True, "rights": rights, "promoted_by": actor_id}
                   if any(rights.values()) else {"status": "member", "can_send_messages": True})
        else:
            error(404, "Not Found: method not implemented")
        change_member(engine, gid, uid, new, engine.state["bot"])
        return True
