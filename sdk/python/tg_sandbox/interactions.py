"""Bot-owned polls, local reactions, and synthetic inline query fixtures."""
import time
from .engine import ApiError, bad, clone, integer
from .groups import groups, linked, present, group_message
from .json_boundary import loads
from .profile import effective_bot

EMOJI_REACTIONS = set("👍 👎 ❤ ❤️ 🔥 🥰 👏 😁 🤔 🤯 😱 🤬 😢 🎉 🤩 🤮 💩 🙏 👌 🕊 🕊️ 🤡 🥱 🥴 😍 🐳 ❤‍🔥 ❤️‍🔥 🌚 🌭 💯 🤣 ⚡ 🍌 🏆 💔 🤨 😐 🍓 🍾 💋 🖕 😈 😴 😭 🤓 👻 👨‍💻 👀 🎃 🙈 😇 😨 🤝 ✍ ✍️ 🤗 🫡 🎅 🎄 ☃ ☃️ 💅 🤪 🗿 🆒 💘 🙉 🦄 😘 💊 🙊 😎 👾 🤷‍♂ 🤷‍♂️ 🤷 🤷‍♀ 🤷‍♀️ 😡".split())


def state(engine):
    return engine.state.setdefault("interactions", {
        "poll_votes": {}, "reactions": {}, "inline_queries": {}, "next_inline": 0,
    })


def fields(params, allowed, required=()):
    if set(params) - set(allowed) or set(required) - set(params):
        bad("invalid interaction parameters")


def array(value):
    if isinstance(value, str):
        value = loads(value)
    if not isinstance(value, list):
        bad("invalid interaction list")
    return value


def flag(value):
    if value in ("true", "false", "1", "0"):
        return value in ("true", "1")
    if type(value) is not bool:
        bad("invalid flag")
    return value


def message(engine, chat, mid):
    result = next((m for m in engine.state["messages"] if m["chat"]["id"] == chat and m["message_id"] == mid), None)
    if not result:
        bad("message not found")
    return result


def peers(engine, chat):
    return linked(engine, chat) if chat < 0 else [engine]


def capacity(engine, kinds):
    allowed = engine.state["allowed_updates"]
    count = sum(not allowed or kind in allowed for kind in kinds)
    if len(engine.state["updates"]) + count > 10000:
        raise ApiError(429, "Sandbox update capacity reached")


def update_poll(engine, msg, poll):
    for peer in peers(engine, msg["chat"]["id"]):
        for item in peer.state["messages"]:
            if item.get("poll", {}).get("id") == poll["id"]:
                item["poll"] = clone(poll)


def poll_create(engine, p):
    allowed = ("chat_id", "question", "options", "is_anonymous", "type", "allows_multiple_answers",
               "correct_option_id", "explanation", "is_closed")
    fields(p, allowed, ("chat_id", "question", "options"))
    chat = integer(p["chat_id"])
    question = p["question"]
    options = array(p["options"])
    if not isinstance(question, str) or not 1 <= len(question) <= 300 or not 2 <= len(options) <= 12:
        bad("invalid poll")
    parsed = []
    for option in options:
        if isinstance(option, dict):
            fields(option, ("text",), ("text",))
            option = option["text"]
        if not isinstance(option, str) or not 1 <= len(option) <= 100:
            bad("invalid poll option")
        parsed.append({"text": option, "voter_count": 0})
    kind = p.get("type", "regular")
    multiple = flag(p.get("allows_multiple_answers", False))
    anonymous = flag(p.get("is_anonymous", True))
    closed = flag(p.get("is_closed", False))
    if kind not in ("regular", "quiz") or kind == "quiz" and multiple:
        bad("invalid poll type")
    poll = {"question": question, "options": parsed, "total_voter_count": 0,
            "is_closed": closed, "is_anonymous": anonymous, "type": kind,
            "allows_multiple_answers": multiple}
    if kind == "quiz":
        correct = integer(p.get("correct_option_id", -1))
        if not 0 <= correct < len(parsed):
            bad("invalid correct option")
        poll["correct_option_id"] = correct
        if "explanation" in p:
            if not isinstance(p["explanation"], str) or len(p["explanation"]) > 200:
                bad("invalid explanation")
            poll["explanation"] = p["explanation"]
    elif "correct_option_id" in p or "explanation" in p:
        bad("quiz option on regular poll")
    if chat < 0:
        group = groups(engine).get(str(chat))
        if not group:
            bad("chat not found")
        member = group["members"].get(str(engine.state["bot"]["id"]), {})
        if member.get("status") == "restricted" and not member.get("can_send_polls", False):
            raise ApiError(403, "Forbidden: group member cannot send polls")
        msg = group_message(engine, chat, engine.state["bot"]["id"], "")
    else:
        account = engine.state["accounts"].get(str(chat))
        if not account:
            bad("chat not found")
        if account["blocked"] or not account["started"]:
            raise ApiError(403, "Forbidden: bot cannot send to this user")
        if len(engine.state["messages"]) >= 10000:
            raise ApiError(429, "Sandbox message capacity reached")
        msg = engine.message(effective_bot(engine), engine.chat(account), "")
    pid = f"sandbox-poll-{engine.state['bot']['id']}-{msg['message_id']}"
    poll["id"] = pid
    for peer in peers(engine, chat):
        item = message(peer, chat, msg["message_id"])
        item.pop("text", None)
        item["poll"] = clone(poll)
    state(engine)["poll_votes"][pid] = {"chat_id": chat, "message_id": msg["message_id"], "votes": {}}
    return clone(message(engine, chat, msg["message_id"]))


def poll_owner(engine, pid):
    msg = next((m for m in engine.state["messages"] if m.get("poll", {}).get("id") == pid), None)
    if not msg:
        bad("poll not found")
    for peer in peers(engine, msg["chat"]["id"]):
        if pid in state(peer)["poll_votes"]:
            return peer, msg
    bad("poll not found")


def poll_vote(engine, p):
    fields(p, ("poll_id", "user_id", "option_ids"), ("poll_id", "user_id", "option_ids"))
    uid = integer(p["user_id"])
    account = engine.state["accounts"].get(str(uid))
    if not account or account["blocked"] or not isinstance(p["poll_id"], str):
        bad("invalid poll voter")
    owner, msg = poll_owner(engine, p["poll_id"])
    poll = clone(msg["poll"])
    chat = msg["chat"]["id"]
    if chat > 0 and (uid != chat or not account["started"]) or chat < 0 and not present(groups(engine)[str(chat)]["members"].get(str(uid), {})):
        raise ApiError(403, "Forbidden: poll inaccessible")
    values = array(p["option_ids"])
    if (poll["is_closed"] or any(type(v) is not int or not 0 <= v < len(poll["options"]) for v in values)
            or len(set(values)) != len(values) or not poll["allows_multiple_answers"] and len(values) > 1):
        bad("invalid poll vote")
    votes = state(owner)["poll_votes"][poll["id"]]["votes"]
    old = votes.get(str(uid), [])
    if old == values:
        return poll
    if poll["type"] == "quiz" and old:
        bad("quiz vote cannot change")
    kinds = ["poll"] if poll["is_anonymous"] else ["poll", "poll_answer"]
    capacity(owner, kinds)
    if values:
        votes[str(uid)] = sorted(values)
    else:
        votes.pop(str(uid), None)
    poll["total_voter_count"] = len(votes)
    for i, option in enumerate(poll["options"]):
        option["voter_count"] = sum(i in value for value in votes.values())
    update_poll(owner, msg, poll)
    if not poll["is_anonymous"]:
        owner.enqueue("poll_answer", {"poll_id": poll["id"], "user": account["user"], "option_ids": sorted(values)})
    owner.enqueue("poll", poll)
    return poll


def poll_stop(engine, p):
    fields(p, ("chat_id", "message_id"), ("chat_id", "message_id"))
    msg = message(engine, integer(p["chat_id"]), integer(p["message_id"]))
    poll = clone(msg.get("poll"))
    if not poll or poll["is_closed"] or poll["id"] not in state(engine)["poll_votes"]:
        bad("poll cannot be stopped")
    capacity(engine, ["poll"])
    poll["is_closed"] = True
    update_poll(engine, msg, poll)
    engine.enqueue("poll", poll)
    return poll


def reaction_list(value, user=False):
    reactions = array(value)
    if len(reactions) > 1:
        bad("too many reactions")
    result = []
    for reaction in reactions:
        if not isinstance(reaction, dict):
            bad("invalid reaction")
        kind = reaction.get("type")
        key = "emoji" if kind == "emoji" else "custom_emoji_id" if kind == "custom_emoji" else None
        if not key or set(reaction) != {"type", key} or not isinstance(reaction[key], str) or not reaction[key]:
            bad("invalid reaction")
        if kind == "emoji" and reaction[key] not in EMOJI_REACTIONS or kind == "custom_emoji" and len(reaction[key]) > 128:
            bad("invalid reaction")
        if reaction in result:
            bad("duplicate reaction")
        result.append(clone(reaction))
    return result


def reaction(engine, p, user=False):
    allowed = ("chat_id", "message_id", "reaction", "user_id") if user else ("chat_id", "message_id", "reaction", "is_big")
    fields(p, allowed, ("chat_id", "message_id") + (("user_id", "reaction") if user else ()))
    chat, mid = integer(p["chat_id"]), integer(p["message_id"])
    msg = message(engine, chat, mid)
    uid = integer(p["user_id"]) if user else engine.state["bot"]["id"]
    actor = engine.state["accounts"].get(str(uid)) if user else None
    if user and (not actor or actor["blocked"]):
        bad("invalid reacting user")
    if chat < 0:
        member = groups(engine)[str(chat)]["members"].get(str(uid), {})
        if not present(member):
            raise ApiError(403, "Forbidden: reaction not permitted")
    elif user and (uid != chat or not actor["started"]):
        raise ApiError(403, "Forbidden: reaction not permitted")
    elif not user and engine.state["accounts"].get(str(chat), {}).get("blocked", False):
        raise ApiError(403, "Forbidden: reaction not permitted")
    if not user and "is_big" in p:
        flag(p["is_big"])
    values = reaction_list(p.get("reaction", []), user)
    key = f"{chat}:{mid}:{uid}"
    old = state(engine)["reactions"].get(key, [])
    if old == values:
        return True
    eligible = []
    if user and chat < 0:
        for peer in peers(engine, chat):
            member = groups(peer)[str(chat)]["members"].get(str(peer.state["bot"]["id"]), {})
            if member.get("status") == "administrator" and "message_reaction" in peer.state["allowed_updates"]:
                capacity(peer, ["message_reaction"])
                eligible.append(peer)
    for peer in peers(engine, chat):
        if values:
            state(peer)["reactions"][key] = clone(values)
        else:
            state(peer)["reactions"].pop(key, None)
    for peer in eligible:
        peer.enqueue("message_reaction", {"chat": msg["chat"], "message_id": mid, "user": actor["user"],
                                         "date": int(time.time()), "old_reaction": old, "new_reaction": values})
    return True


def inline_query(engine, p):
    fields(p, ("user_id", "query", "offset", "chat_type"), ("user_id", "query"))
    uid = integer(p["user_id"])
    account = engine.state["accounts"].get(str(uid))
    query, offset = p["query"], p.get("offset", "")
    if not account or account["blocked"] or not isinstance(query, str) or len(query) > 256 or not isinstance(offset, str) or len(offset.encode()) > 64:
        bad("invalid inline query")
    if "chat_type" in p and p["chat_type"] not in ("sender", "private", "group", "supergroup", "channel"):
        bad("invalid inline chat type")
    data = state(engine)
    if len(data["inline_queries"]) >= 10000:
        raise ApiError(429, "Sandbox inline query capacity reached")
    capacity(engine, ["inline_query"])
    data["next_inline"] += 1
    result = {"id": f"sandbox-inline-{engine.state['bot']['id']}-{data['next_inline']}",
              "from": clone(account["user"]), "query": query, "offset": offset}
    if "chat_type" in p:
        result["chat_type"] = p["chat_type"]
    data["inline_queries"][result["id"]] = {"query": result, "answered": False}
    engine.enqueue("inline_query", result)
    return clone(result)


def answer_inline(engine, p):
    fields(p, ("inline_query_id", "results", "cache_time", "is_personal", "next_offset"), ("inline_query_id", "results"))
    qid = p["inline_query_id"]
    queries = state(engine)["inline_queries"]
    if not isinstance(qid, str) or qid not in queries or queries[qid]["answered"]:
        bad("inline query not found")
    results = array(p["results"])
    if len(results) > 50:
        bad("too many inline results")
    seen = set()
    for result in results:
        if (not isinstance(result, dict) or result.get("type") != "article" or not isinstance(result.get("id"), str)
                or not 1 <= len(result["id"].encode()) <= 64 or result["id"] in seen
                or not isinstance(result.get("title"), str) or not 1 <= len(result["title"]) <= 256
                or not isinstance(result.get("input_message_content"), dict)
                or not isinstance(result["input_message_content"].get("message_text"), str)
                or not 1 <= len(result["input_message_content"]["message_text"]) <= 4096):
            bad("invalid inline result")
        seen.add(result["id"])
    if "cache_time" in p and integer(p["cache_time"]) < 0:
        bad("invalid inline cache")
    if "is_personal" in p:
        flag(p["is_personal"])
    if "next_offset" in p and (not isinstance(p["next_offset"], str) or len(p["next_offset"].encode()) > 64):
        bad("invalid inline offset")
    queries[qid].update(answered=True, results=clone(results))
    return True


def bot_method(engine, method, params):
    if method == "sendPoll":
        return poll_create(engine, params)
    if method == "stopPoll":
        return poll_stop(engine, params)
    if method == "setMessageReaction":
        return reaction(engine, params)
    return answer_inline(engine, params)


def control(engine, verb, path, params):
    if verb == "GET":
        data = state(engine)
        if path == "/polls/votes":
            return clone(data["poll_votes"])
        if path == "/reactions":
            return clone(data["reactions"])
        return clone(list(data["inline_queries"].values()))
    if verb != "POST":
        raise ApiError(405, "Method not allowed")
    if path == "/polls/votes":
        return poll_vote(engine, params)
    if path == "/reactions":
        return reaction(engine, params, user=True)
    return inline_query(engine, params)
