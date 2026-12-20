"""Additional message methods for local chats."""
import copy
import math

from .engine import ApiError, bad, integer

ACTIONS = {"typing", "upload_photo", "record_video", "upload_video", "record_voice",
           "upload_voice", "upload_document", "choose_sticker", "find_location",
           "record_video_note", "upload_video_note"}


def send(engine, method, params):
    from .groups import group_message, linked, groups
    from .profile import effective_bot

    if method in ("forwardMessages", "copyMessages"):
        import json
        if set(params) - {"chat_id", "from_chat_id", "message_ids"}:
            bad("unsupported forwarding parameter")
        ids = params.get("message_ids")
        if isinstance(ids, str):
            try:
                ids = json.loads(ids)
            except ValueError:
                bad("invalid message IDs")
        if (not isinstance(ids, list) or not 1 <= len(ids) <= 100
                or any(type(mid) is not int or mid < 1 or i and mid <= ids[i - 1] for i, mid in enumerate(ids))):
            bad("invalid message IDs")
        try:
            source_chat = integer(params.get("from_chat_id", 0))
        except (TypeError, ValueError):
            bad("invalid source")
        result = []
        for mid in ids:
            original = next((m for m in engine.state["messages"] if m["chat"]["id"] == source_chat and m["message_id"] == mid), None)
            if not original or any(k in original for k in ("has_protected_content", "successful_payment", "invoice", "web_app_data")):
                continue
            sent = send(engine, "forwardMessage" if method == "forwardMessages" else "copyMessage",
                        {"chat_id": params.get("chat_id"), "from_chat_id": source_chat, "message_id": mid})
            result.append({"message_id": sent["message_id"]})
        return result

    def destination(chat_id):
        if chat_id < 0:
            return group_message(engine, chat_id, engine.state["bot"]["id"], "")
        account = engine.state["accounts"].get(str(chat_id))
        if not account:
            bad("chat not found")
        if not account["started"] or account["blocked"]:
            raise ApiError(403, "Forbidden: bot cannot send to this user")
        return engine.message(effective_bot(engine), engine.chat(account), "")

    def fields(allowed):
        if set(params) - set(allowed):
            bad("unsupported message parameter")

    def number(value):
        if type(value) not in (int, float, str):
            bad("invalid number")
        try:
            result = float(value)
        except (ValueError, OverflowError):
            bad("invalid number")
        if not math.isfinite(result):
            bad("invalid number")
        return result

    try:
        chat = integer(params.get("chat_id", 0))
    except (ValueError, TypeError):
        bad("invalid chat")
    if not chat:
        bad("invalid chat")
    if method == "sendChatAction":
        fields(("chat_id", "action"))
        if not isinstance(params.get("action"), str) or params["action"] not in ACTIONS:
            bad("invalid chat action")
        if chat < 0:
            group = groups(engine).get(str(chat))
            member = group and group["members"].get(str(engine.state["bot"]["id"]))
            if not group or group["chat"]["type"] == "channel" or not member or not member.get("can_send_messages") or member["status"] not in ("creator", "administrator", "member", "restricted"):
                bad("chat action not permitted")
        else:
            account = engine.state["accounts"].get(str(chat))
            if not account:
                bad("chat not found")
            if not account["started"] or account["blocked"]:
                raise ApiError(403, "Forbidden: bot cannot send to this user")
        return True
    if method == "sendLocation":
        fields(("chat_id", "latitude", "longitude", "horizontal_accuracy"))
        lat, lon = number(params.get("latitude")), number(params.get("longitude"))
        if abs(lat) > 90 or abs(lon) > 180:
            bad("invalid location")
        location = {"latitude": lat, "longitude": lon}
        if "horizontal_accuracy" in params:
            accuracy = number(params["horizontal_accuracy"])
            if not 0 <= accuracy <= 1500:
                bad("invalid location")
            location["horizontal_accuracy"] = accuracy
        content = {"location": location}
    elif method == "sendVenue":
        optional = ("foursquare_id", "foursquare_type", "google_place_id", "google_place_type")
        fields(("chat_id", "latitude", "longitude", "title", "address", *optional))
        lat, lon = number(params.get("latitude")), number(params.get("longitude"))
        if (abs(lat) > 90 or abs(lon) > 180
                or any(not isinstance(params.get(k), str) or not params[k] for k in ("title", "address"))
                or any(k in params and not isinstance(params[k], str) for k in optional)):
            bad("invalid venue")
        content = {"venue": {"location": {"latitude": lat, "longitude": lon},
                             **{k: params[k] for k in ("title", "address", *optional) if k in params}}}
    elif method == "sendContact":
        fields(("chat_id", "phone_number", "first_name", "last_name", "vcard"))
        if (not isinstance(params.get("phone_number"), str) or not params["phone_number"]
                or not isinstance(params.get("first_name"), str) or not params["first_name"]
                or any(k in params and not isinstance(params[k], str) for k in ("last_name", "vcard"))
                or len(params.get("vcard", "").encode()) > 2048):
            bad("invalid contact")
        content = {"contact": {k: params[k] for k in ("phone_number", "first_name", "last_name", "vcard") if k in params}}
    else:
        fields(("chat_id", "from_chat_id", "message_id"))
        try:
            source_chat = integer(params.get("from_chat_id", 0))
            mid = integer(params.get("message_id", 0))
        except (TypeError, ValueError):
            bad("invalid source")
        original = next((m for m in engine.state["messages"] if m["chat"]["id"] == source_chat and m["message_id"] == mid), None)
        if not original or any(k in original for k in ("has_protected_content", "successful_payment", "invoice", "web_app_data")):
            bad("message cannot be copied or forwarded")
        content = copy.deepcopy(original)
        for key in ("message_id", "from", "chat", "date", "edit_date", "reply_to_message", "reply_markup", "sender_chat",
                    "sender_business_bot", "business_connection_id", "media_group_id"):
            content.pop(key, None)
        if method == "forwardMessage":
            if original.get("forward_origin"):
                origin = copy.deepcopy(original["forward_origin"])
            elif original.get("sender_chat"):
                origin = {"type": "channel", "date": original["date"], "chat": original["sender_chat"], "message_id": mid}
            else:
                origin = {"type": "user", "date": original["date"], "sender_user": original.get("from")}
            content["forward_origin"] = origin
        else:
            content.pop("forward_origin", None)
    msg = destination(chat)
    targets = [msg]
    if chat < 0:
        targets = [m for peer in linked(engine, chat) for m in peer.state["messages"]
                   if m["chat"]["id"] == chat and m["message_id"] == msg["message_id"]]
    for target in targets:
        target.pop("text", None)
        target.pop("entities", None)
        target.update(copy.deepcopy(content))
    return {"message_id": msg["message_id"]} if method == "copyMessage" else copy.deepcopy(targets[0])
