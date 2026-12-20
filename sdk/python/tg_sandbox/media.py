"""Bounded local media fixtures. Files never refer to external paths or URLs."""
import base64
import hashlib
import json
from .json_boundary import loads as load_wire_json
import re
import struct
import time
import zlib
from urllib.parse import unquote
from email.parser import BytesParser
from email.policy import default as email_policy

from .engine import ApiError, bad, clone, integer
from .formatting import format_text, assign


MEDIA_METHODS = {
    "sendDocument": "document", "sendPhoto": "photo", "sendVideo": "video",
    "sendAudio": "audio", "sendVoice": "voice", "sendAnimation": "animation",
    "sendVideoNote": "video_note", "sendSticker": "sticker",
}
MEDIA_FIELDS = {
    "video": {"duration", "width", "height"}, "audio": {"duration", "performer", "title"},
    "voice": {"duration"}, "animation": {"duration", "width", "height"},
    "video_note": {"duration", "length"}, "sticker": {"emoji"},
}


def typed_mime(kind, data):
    signatures = {
        "mp4": len(data) >= 8 and data[4:8] == b"ftyp",
        "webm": data.startswith(b"\x1a\x45\xdf\xa3"),
        "mp3": data.startswith(b"ID3") or len(data) >= 2 and data[0] == 255 and data[1] & 224 == 224,
        "ogg": data.startswith(b"OggS"),
        "gif": data.startswith((b"GIF87a", b"GIF89a")),
        "webp": len(data) >= 12 and data.startswith(b"RIFF") and data[8:12] == b"WEBP",
        "png": data.startswith(b"\x89PNG\r\n\x1a\n"),
        "tgs": data.startswith(b"\x1f\x8b"),
    }
    supported = {
        "video": {"mp4": "video/mp4", "webm": "video/webm"},
        "audio": {"mp3": "audio/mpeg", "mp4": "audio/mp4"},
        "voice": {"ogg": "audio/ogg", "mp3": "audio/mpeg", "mp4": "audio/mp4"},
        "animation": {"gif": "image/gif", "mp4": "video/mp4"},
        "video_note": {"mp4": "video/mp4"},
        "sticker": {"webp": "image/webp", "png": "image/png", "tgs": "application/x-tgsticker", "webm": "video/webm"},
    }
    for signature, mime in supported[kind].items():
        if signatures[signature]:
            return mime
    bad("unsupported local media signature")


def typed_media(kind, metadata, params):
    result = clone(metadata)
    for key in sorted(MEDIA_FIELDS[kind]):
        if key in ("title", "performer", "emoji"):
            if key in params:
                value = params[key]
                if not isinstance(value, str) or len(value) > 256:
                    bad("invalid media metadata")
                result[key] = value
        else:
            value = integer(params.get(key, 0))
            if not 0 <= value <= 2147483647:
                bad("invalid media metadata")
            result[key] = value
    if kind == "sticker":
        result.update(type="regular", width=0, height=0,
                      is_animated=metadata["mime_type"] == "application/x-tgsticker",
                      is_video=metadata["mime_type"] == "video/webm")
    if kind in ("voice", "video_note", "sticker"):
        result.pop("file_name", None)
    if kind in ("video_note", "sticker"):
        result.pop("mime_type", None)
    return result


def stored_kind(stored):
    return stored.get("kind", "photo" if stored["photo"] else "document")


def parse_multipart(content_type, raw):
    if "\r" in content_type or "\n" in content_type:
        bad("invalid document upload")
    msg = BytesParser(policy=email_policy).parsebytes(
        b"Content-Type: " + content_type.encode("ascii") + b"\r\nMIME-Version: 1.0\r\n\r\n" + raw)
    if not msg.is_multipart() or msg.defects:
        bad("invalid document upload")
    fields, files = {}, {}
    for part in msg.iter_parts():
        name = part.get_param("name", header="content-disposition")
        filename = part.get_filename()
        if not isinstance(name, str) or name in fields or name in files or part.is_multipart():
            bad("invalid document upload")
        data = part.get_payload(decode=True)
        if filename is None:
            fields[name] = data.decode("utf-8")
        else:
            if len(data) < 1 or len(data) > 1048576:
                raise ApiError(413, "Sandbox document exceeds size limit")
            files[name] = (filename, data)
    if len(files) > 10:
        bad("invalid document upload")
    return {**fields, "__files": files}


def photo_size(data):
    if data.startswith(b"\x89PNG\r\n\x1a\n"):
        pos, width, height, ended, chunks = 8, 0, 0, False, []
        while pos + 12 <= len(data):
            size = int.from_bytes(data[pos:pos + 4], "big")
            kind = data[pos + 4:pos + 8]
            if size > len(data) - pos - 12:
                bad("invalid or unsupported photo")
            body = data[pos + 8:pos + 8 + size]
            crc = int.from_bytes(data[pos + 8 + size:pos + 12 + size], "big")
            if zlib.crc32(kind + body) & 0xffffffff != crc:
                bad("invalid or unsupported photo")
            if kind == b"IHDR" and size == 13:
                width, height = struct.unpack(">II", body[:8])
            if kind == b"IDAT":
                chunks.append(body)
            if kind == b"IEND":
                ended = True
                break
            pos += size + 12
        if not ended or not chunks or not width or not height or width > 4096 or height > 4096 or width * height > 4000000:
            bad("invalid or unsupported photo")
        try:
            dec = zlib.decompressobj()
            pixels = dec.decompress(b"".join(chunks), 64 * 1024 * 1024)
            if not pixels or not dec.eof:
                bad("invalid or unsupported photo")
        except zlib.error:
            bad("invalid or unsupported photo")
        return width, height
    if data.startswith(b"\xff\xd8") and data.endswith(b"\xff\xd9"):
        pos = 2
        while pos + 4 < len(data):
            if data[pos] != 255:
                break
            marker = data[pos + 1]
            size = int.from_bytes(data[pos + 2:pos + 4], "big")
            if size < 2 or pos + 2 + size > len(data):
                break
            if marker in (0xc0, 0xc1, 0xc2) and size >= 8:
                height, width = struct.unpack(">HH", data[pos + 5:pos + 9])
                if 0 < width <= 4096 and 0 < height <= 4096 and width * height <= 4000000:
                    return width, height
                break
            pos += 2 + size
    bad("invalid or unsupported photo")


def store_file(engine, kind, filename, data, params=None):
    if (not isinstance(filename, str) or filename in ("", ".", "..") or len(filename.encode()) > 255
            or any(c in "/\\:" or ord(c) < 32 or ord(c) == 127 for c in filename)):
        bad("invalid document name")
    if not isinstance(data, bytes) or not 1 <= len(data) <= 1048576:
        bad("invalid document upload")
    bot = engine.state["bot"]["id"]
    unique = "sandbox-unique-" + hashlib.sha256(data).hexdigest()
    file_id = "sandbox-doc-" + hashlib.sha256(f"{bot}:{unique}:{filename}".encode()).hexdigest()
    photo = None
    if kind == "photo":
        width, height = photo_size(data)
        file_id = "sandbox-photo-" + hashlib.sha256(f"photo:{bot}:{unique}".encode()).hexdigest()
        photo = {"file_id": file_id, "file_unique_id": unique, "width": width, "height": height, "file_size": len(data)}
    mime = ("image/png" if data.startswith(b"\x89PNG\r\n\x1a\n") else "image/jpeg" if data.startswith(b"\xff\xd8")
            else "text/plain; charset=utf-8" if all(c in (9, 10, 13) or c >= 32 for c in data[:512]) else "application/octet-stream")
    if kind in MEDIA_FIELDS:
        mime = typed_mime(kind, data)
        file_id = "sandbox-doc-" + hashlib.sha256(f"{kind}:{bot}:{unique}:{filename}".encode()).hexdigest()
    meta = {"file_id": file_id, "file_unique_id": unique, "file_name": filename, "mime_type": mime, "file_size": len(data)}
    files = engine.state["documents"]
    if file_id not in files and (len(files) >= 256 or sum(v["metadata"]["file_size"] for v in files.values()) + len(data) > 8 * 1024 * 1024):
        raise ApiError(429, "Sandbox document capacity reached")
    record = {"metadata": meta, "data": base64.b64encode(data).decode(), "photo": photo}
    if kind in MEDIA_FIELDS:
        record.update(kind=kind, typed=typed_media(kind, meta, params or {}))
    files[file_id] = record
    return files[file_id]


def send_one(engine, kind, p, incoming=False, enqueue=True):
    files = p.get("__files", {})
    field = "user_id" if incoming else "chat_id"
    uid = integer(p.get(field, 100001 if incoming else 0))
    caption_fields = {"caption", "caption_entities", "parse_mode"} if kind not in ("video_note", "sticker") else set()
    if set(p) - ({field, kind, "__files"} | caption_fields | MEDIA_FIELDS.get(kind, set())):
        bad("unsupported document parameter")
    caption, entities = format_text(p, "caption", caption=True)
    if uid < 1:
        bad("invalid document caption or chat")
    account = engine.state["accounts"].get(str(uid))
    if not account:
        bad("chat not found")
    if account["blocked"] or not incoming and not account["started"]:
        raise ApiError(403, "Forbidden: virtual chat inaccessible")
    if files:
        ref = p.get(kind)
        part = ref[9:] if isinstance(ref, str) and ref.startswith("attach://") else kind if kind not in p else None
        if len(files) != 1 or part not in files:
            bad("invalid document source")
        filename, data = files[part]
        stored = store_file(engine, kind, filename, data, p)
    else:
        if incoming:
            bad("invalid document source")
        stored = engine.state["documents"].get(p.get(kind))
        if not stored or stored_kind(stored) != kind:
            bad("unknown or mismatched media file_id")
    if incoming:
        account["started"] = True
    sender = account["user"] if incoming else engine.state["bot"]
    msg = engine.message(sender, engine.chat(account), "")
    msg.pop("text", None)
    if stored["photo"]:
        msg["photo"] = [clone(stored["photo"])]
    elif kind in MEDIA_FIELDS:
        msg[kind] = clone(stored["typed"])
        if kind == "animation":
            msg["document"] = clone(stored["metadata"])
    else:
        msg["document"] = clone(stored["metadata"])
    if caption:
        msg["caption"] = caption
    assign(msg, entities, "caption_entities")
    if incoming and enqueue:
        engine.enqueue("message", msg)
    return msg


def send_media(engine, path, p, incoming=False):
    if path == "/media-groups":
        return media_group(engine, p, incoming)
    return send_one(engine, "photo" if path == "/photos" else "document", p, incoming)


def media_group(engine, p, incoming):
    items = p.get("media")
    if isinstance(items, str):
        items = load_wire_json(items)
    if not isinstance(items, list) or not 2 <= len(items) <= 10:
        bad("invalid media group")
    if any(not isinstance(item, dict) or not isinstance(item.get("type"), str) for item in items):
        bad("invalid media group")
    types = {item["type"] for item in items}
    if not (types <= {"photo", "video"} or types in ({"audio"}, {"document"})):
        bad("invalid media group")
    before = clone(engine.state)
    results = []
    try:
        for item in items:
            kind = item["type"]
            ref = item.get("media")
            files = p.get("__files", {})
            part = ref[9:] if isinstance(ref, str) and ref.startswith("attach://") else None
            args = {"user_id" if incoming else "chat_id": p.get("user_id" if incoming else "chat_id", 100001)}
            for key in {"caption", "caption_entities", "parse_mode"} | MEDIA_FIELDS.get(kind, set()):
                if key in item:
                    args[key] = item[key]
            if part is not None and part in files:
                args["__files"] = {kind: files[part]}
            elif not incoming and part is None:
                args[kind] = ref
            else:
                bad("invalid media group source")
            results.append(send_one(engine, kind, args, incoming, enqueue=False))
        gid = f"sandbox-group-{engine.state['bot']['id']}-{results[0]['message_id']}"
        for msg in results:
            msg["media_group_id"] = gid
            if incoming:
                engine.enqueue("message", msg)
        return results
    except BaseException:
        engine.state = before
        raise


def media_bot(engine, method, p):
    if method == "getFile":
        stored = engine.state["documents"].get(p.get("file_id"))
        if not stored or len(p) != 1:
            bad("unknown file_id")
        meta = stored["metadata"]
        folder = "photos" if stored["photo"] else "documents"
        return {k: meta[k] for k in ("file_id", "file_unique_id", "file_size")} | {"file_path": folder + "/" + meta["file_id"]}
    if method == "editMessageCaption":
        uid, mid = integer(p.get("chat_id", 0)), integer(p.get("message_id", 0))
        caption, entities = format_text(p, "caption", caption=True)
        if set(p) - {"chat_id", "message_id", "caption", "caption_entities", "parse_mode"}:
            bad("invalid caption")
        msg = next((m for m in engine.state["messages"] if m["message_id"] == mid and m["chat"]["id"] == uid), None)
        if not msg or not msg["from"]["is_bot"] or not any(kind in msg for kind in ("document", "photo", "video", "audio", "voice", "animation")):
            bad("caption cannot be edited")
        if msg.get("caption", "") == caption and msg.get("caption_entities", []) == entities:
            bad("message is not modified")
        if caption:
            msg["caption"] = caption
        else:
            msg.pop("caption", None)
        assign(msg, entities, "caption_entities")
        msg["edit_date"] = int(time.time())
        return msg
    if method == "sendMediaGroup":
        return media_group(engine, p, False)
    return send_one(engine, MEDIA_METHODS[method], p)


def download(root, path, query):
    parts = path[len("/file/bot"):].split("/")
    if len(parts) != 3 or query or parts[1] not in ("documents", "photos"):
        raise ApiError(404, "Not Found")
    with root.lock:
        token = unquote(parts[0], errors="strict")
        target = next((b for b in root.partitions.values() if b.token == token), None)
        if target is None:
            raise ApiError(401, "Unauthorized")
        stored = target.state["documents"].get(parts[2])
        if not stored or bool(stored["photo"]) != (parts[1] == "photos"):
            raise ApiError(404, "Not Found")
        return base64.b64decode(stored["data"])
