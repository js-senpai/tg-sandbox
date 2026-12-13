"""Source-only SDK for the local TG Sandbox runtime."""
import json
import http.client
import os
import re
import secrets
import subprocess
import threading
import time
import queue
from pathlib import Path
from types import MappingProxyType
from urllib.parse import urlencode

class _TransientTransport(RuntimeError):
    pass

def _validate(config):
    if not isinstance(config, dict) and not hasattr(config, "get"):
        raise ValueError("Invalid sandbox configuration")
    root = config.get("api_root")
    token = config.get("bot_token")
    key = config.get("control_key")
    if (config.get("protocol_version") != 1
        or not isinstance(root, str)
        or not re.fullmatch(r"http://127\.0\.0\.1:[1-9][0-9]{0,4}", root)
        or int(root.rsplit(":", 1)[1]) > 65535
        or not isinstance(token, str)
        or not re.fullmatch(r"1234[0-9]{2}:[a-f0-9]{48}", token)
        or not 123456 <= int(token.split(":")[0]) <= 123487
        or not isinstance(key, str) or not key or len(key) > 256
        or any(not 33 <= ord(c) <= 126 for c in key)):
        raise ValueError("Invalid local sandbox configuration")
    return MappingProxyType(dict(protocol_version=1, api_root=root, bot_token=token, control_key=key))

def _terminate(process):
    if process is None:
        return
    try:
        if process.poll() is None:
            process.terminate()
            try:
                process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait(timeout=5)
    finally:
        if process.stdout is not None:
            process.stdout.close()

def _startup(process, timeout):
    results = queue.Queue(maxsize=1)
    def read():
        try:
            results.put(process.stdout.readline(8193))
        except Exception:
            results.put(b"")
    thread = threading.Thread(target=read, daemon=True)
    thread.start()
    try:
        line = results.get(timeout=timeout)
    except queue.Empty:
        raise TimeoutError("Sandbox startup timed out") from None
    if not line or len(line)>8192 or not line.endswith(b"\n"):
        raise RuntimeError("Invalid sandbox startup record")
    try:
        return _validate(json.loads(line))
    except (ValueError, TypeError):
        raise RuntimeError("Invalid sandbox startup record") from None

class _Adapters:
    def __init__(self, sandbox):
        self._sandbox = sandbox

    def ptb(self):
        self._sandbox._ensure()
        root = self._sandbox.api_root
        return {"base_url": root + "/bot", "base_file_url": root + "/file/bot"}

    def aiogram(self):
        self._sandbox._ensure()
        from aiogram.client.session.aiohttp import AiohttpSession
        from aiogram.client.telegram import TelegramAPIServer
        return AiohttpSession(api=TelegramAPIServer.from_base(self._sandbox.api_root))

def _group_id(value):
    if type(value) is not int or not -9007199254740991 <= value < 0:
        raise ValueError("Invalid group ID")
    return value

def _positive_id(value):
    if type(value) is not int or not 1 <= value <= 9007199254740991:
        raise ValueError("Invalid positive ID")
    return value

def _enabled_flag(value):
    if type(value) is not bool:
        raise ValueError("Invalid enabled flag")
    return value

def _connection_id(value):
    if not isinstance(value, str) or not value or len(value) > 256:
        raise ValueError("Invalid business connection ID")
    return value

def _multipart_files(files, fields):
    boundary = "sandbox-" + secrets.token_hex(24)
    parts = []
    for key, value in fields.items():
        if value is not None:
            parts.append(f'--{boundary}\r\nContent-Disposition: form-data; name="{key}"\r\n\r\n{value}\r\n'.encode())
    for kind, data, filename in files:
        if not isinstance(data, (bytes, bytearray)) or not 1 <= len(data) <= 1048576:
            raise ValueError("Invalid media bytes")
        if (not isinstance(filename, str) or not filename or filename in (".", "..")
            or len(filename.encode("utf-8")) > 255
            or any(ord(c) < 32 or ord(c) == 127 or c in '"\\ /:'.replace(" ", "") for c in filename)):
            raise ValueError("Invalid media filename")
        parts.append(f'--{boundary}\r\nContent-Disposition: form-data; name="{kind}"; filename="{filename}"\r\nContent-Type: application/octet-stream\r\n\r\n'.encode())
        parts.extend((bytes(data), b"\r\n"))
    parts.append(f"--{boundary}--\r\n".encode())
    return b"".join(parts), "multipart/form-data; boundary=" + boundary

def _multipart(kind, data, filename, fields):
    return _multipart_files([(kind, data, filename)], fields)

def _album_parts(items, incoming):
    if not isinstance(items, (list, tuple)) or not 2 <= len(items) <= 10:
        raise ValueError("Invalid media group size")
    files, media = [], []
    group_kind = None
    for item in items:
        if not isinstance(item, dict) or item.get("type") not in ("photo", "document") or group_kind and item["type"] != group_kind:
            raise ValueError("Invalid media group type")
        if set(item) - {"type", "data", "filename", "file_id", "caption"}:
            raise ValueError("Invalid media group field")
        group_kind = item["type"]
        if "file_id" in item:
            if incoming or "data" in item or "filename" in item:
                raise ValueError("Invalid media group source")
            ref = _local_file_id(item["file_id"])
        else:
            part = "file" + str(len(files))
            files.append((part, item.get("data"), item.get("filename")))
            ref = "attach://" + part
        entry = {"type": group_kind, "media": ref}
        caption = _media_caption(item.get("caption"))
        if caption is not None:
            entry["caption"] = caption
        media.append(entry)
    return files, media

def _media_caption(caption):
    if caption is not None and (not isinstance(caption, str) or len(caption) > 1024):
        raise ValueError("Invalid media caption")
    return caption

def _local_file_id(file_id):
    if not isinstance(file_id, str) or not re.fullmatch(r"sandbox-(doc|photo)-[a-f0-9]{64}", file_id):
        raise ValueError("Invalid local file ID")
    return file_id

class Sandbox:
    def __init__(self, config, process=None):
        self._config = _validate(config)
        self._process = process
        self._closed = False

    @property
    def config(self):
        return self._config

    @property
    def token(self):
        return self._config["bot_token"]

    @property
    def bot_id(self):
        return int(self.token.split(":")[0])

    def _control(self, path):
        return "/sandbox/v1" + ("" if self.bot_id == 123456 else f"/bots/{self.bot_id}") + path

    @property
    def api_root(self):
        return self._config["api_root"]

    @property
    def studio_url(self):
        return self.api_root + "/studio/"

    @property
    def adapters(self):
        self._ensure()
        return _Adapters(self)

    @classmethod
    def start(cls, binary=None, timeout=10, *, database_path=None):
        if binary is None:
            binary = Path(__file__).parent / 'bin' / ('sandbox.exe' if os.name == 'nt' else 'sandbox')
            if not binary.is_file():
                raise FileNotFoundError('No bundled runtime; provide an explicit executable path')
        if not isinstance(timeout, (float, int)) or not 0 < timeout <= 300:
            raise ValueError("Invalid startup timeout")
        args = [str(Path(binary).resolve()), "-port", "0", "-json"]
        if database_path is not None:
            if not os.fspath(database_path):
                raise ValueError("Invalid database path")
            args.extend(["-db", str(Path(database_path).resolve())])
        process = subprocess.Popen(args,
                                   stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                                   stderr=subprocess.DEVNULL, shell=False)
        try:
            client = cls(_startup(process, timeout), process)
            client._verify()
            return client
        except BaseException:
            _terminate(process)
            raise

    @classmethod
    def attach(cls, config):
        client = cls(config)
        client._verify()
        return client

    def _ensure(self):
        if self._closed:
            raise RuntimeError("Sandbox client is closed")

    def _request(self, path, body=None, key=None):
        self._ensure()
        # Only non-mutating reads are safe to replay after a lost connection.
        # getUpdates can acknowledge events and is deliberately excluded.
        safe = (body is None or path in (
            "/bot" + self.token + "/getMe",
            "/bot" + self.token + "/getWebhookInfo",
        ))
        for attempt in range(3 if safe else 1):
            try:
                return self._request_once(path, body, key)
            except _TransientTransport as exc:
                if not safe or attempt == 2:
                    raise RuntimeError(str(exc)) from None
                time.sleep(0.05 * (attempt + 1))

    def _request_once(self, path, body=None, key=None, *, content_type=None, raw_file=False):
        self._ensure()
        data = None if body is None else body if content_type else json.dumps(body).encode()
        headers = {}
        if data is not None:
            headers["Content-Type"] = content_type or "application/json"
        if key:
            headers["Authorization"] = "Bearer " + key
        # A fresh direct loopback connection per request avoids shared socket
        # state between polling and concurrent control calls. Unlike urllib,
        # do not force the server to close before the client drains the body.
        port = int(self.api_root.rsplit(":", 1)[1])
        conn = http.client.HTTPConnection("127.0.0.1", port, timeout=65)
        phase = "request"
        try:
            conn.request("GET" if body is None else "POST", path, body=data, headers=headers)
            phase = "response_headers"
            with conn.getresponse() as response:
                phase = "response_body"
                limit = 1048576 if raw_file else 64 * 1024 * 1024
                if response.length is not None and response.length > limit:
                    raise RuntimeError("Sandbox response too large")
                raw = response.read(limit + 1)
                if len(raw) > limit:
                    raise RuntimeError("Sandbox response too large")
                if response.length not in (None, 0):
                    raise RuntimeError("Incomplete sandbox response")
                if response.status != 200:
                    error = RuntimeError(f"Sandbox request failed (HTTP {response.status})")
                    error.status = response.status
                    if response.status == 429 and not raw_file:
                        try:
                            retry = json.loads(raw).get("parameters", {}).get("retry_after")
                            if type(retry) is int and 1 <= retry <= 60:
                                error.retry_after = retry
                        except (ValueError, AttributeError, TypeError):
                            pass
                    raise error
                if raw_file:
                    if response.getheader('Content-Type') != 'application/octet-stream':
                        raise RuntimeError('Invalid sandbox file response')
                    return raw
                result = json.loads(raw)
                if result.get("ok") is not True:
                    raise RuntimeError("Sandbox request failed")
                return result["result"]
        except (OSError, http.client.HTTPException) as exc:
            number = getattr(exc, "winerror", None) or getattr(exc, "errno", None)
            error_code = number if isinstance(number, int) else "unknown"
            exit_code = self._process.poll() if self._process is not None else None
            message = f"Local sandbox transport failed ({type(exc).__name__}; code={error_code}; child_exit={exit_code}; phase={phase})"
            if isinstance(exc, (ConnectionResetError, ConnectionAbortedError)) or number in (10054, 10053):
                raise _TransientTransport(message) from None
            raise RuntimeError(message) from None
        except (ValueError, KeyError, AttributeError):
            raise RuntimeError("Invalid sandbox response") from None
        finally:
            conn.close()

    def _verify(self):
        health = self._request("/health")
        if health.get("status") != "ready" or health.get("protocol_version") != 1:
            raise RuntimeError("Sandbox protocol mismatch")
        if self.bot_api("getMe").get("is_bot") is not True:
            raise RuntimeError("Invalid sandbox bot")
        self.messages()

    def bot_api(self, method, **params):
        if not isinstance(method, str) or not re.fullmatch(r"[A-Za-z][A-Za-z0-9]*", method):
            raise ValueError("Invalid Bot API method")
        return self._request("/bot" + self.token + "/" + method, params)

    def list_faults(self):
        return self._request(self._control("/faults"), key=self.config["control_key"])

    def set_fault(self, rule):
        if not isinstance(rule, dict):
            raise ValueError("Invalid fault rule")
        return self._request(self._control("/faults"), rule, self.config["control_key"])

    def clear_faults(self):
        return self._request(self._control("/faults"), {"clear": True}, self.config["control_key"])

    def _snapshot(self, action=None, name=None):
        body = None if action is None else {"action": action, "name": name}
        return self._request(self._control("/snapshots"), body, self.config["control_key"])

    def list_snapshots(self):
        return self._snapshot()

    def create_snapshot(self, name):
        return self._snapshot("create", name)

    def restore_snapshot(self, name):
        return self._snapshot("restore", name)

    def delete_snapshot(self, name):
        return self._snapshot("delete", name)

    def validate_scenario(self, plan):
        if not isinstance(plan, dict):
            raise ValueError("Invalid scenario plan")
        return self._request(self._control("/scenarios/validate"), plan, self.config["control_key"])

    def import_scenario(self, document):
        if not isinstance(document, str):
            raise ValueError("Invalid scenario document")
        try:
            data = document.encode("utf-8")
        except UnicodeEncodeError:
            raise ValueError("Invalid scenario document") from None
        if len(data) > 65536:
            raise ValueError("Invalid scenario document")
        return self._request_once(self._control("/scenarios/validate"), data, self.config["control_key"], content_type="application/json")

    def export_scenario(self, plan):
        return json.dumps(self.validate_scenario(plan), ensure_ascii=False, indent=2) + "\n"

    def run_scenario(self, plan):
        if not isinstance(plan, dict):
            raise ValueError("Invalid scenario plan")
        return self._request(self._control("/scenarios/run"), plan, self.config["control_key"])

    def send_message(self, text, user_id=None):
        body = {"text": text}
        if user_id is not None:
            body["user_id"] = user_id
        return self._request(self._control("/messages"), body, self.config["control_key"])

    def create_user(self, first_name, **profile):
        return self._request(self._control("/users"), {"first_name": first_name, **profile}, self.config["control_key"])

    def attach_user(self, user_id, source_bot_id):
        if type(user_id) is not int or user_id < 1 or type(source_bot_id) is not int or source_bot_id < 1:
            raise ValueError("Invalid user or source bot ID")
        return self._request(self._control(f"/users/{user_id}/attach"), {"source_bot_id": source_bot_id}, self.config["control_key"])

    def users(self):
        return self._request(self._control("/users"), key=self.config["control_key"])

    def update_user_settings(self, user_id, **settings):
        if type(user_id) is not int or user_id < 1:
            raise ValueError("Invalid user ID")
        return self._request(self._control(f"/users/{user_id}/settings"), settings, self.config["control_key"])

    def click_button(self, message_id, row, column):
        return self._request(self._control('/callbacks'), {'message_id': message_id, 'row': row, 'column': column}, self.config['control_key'])

    def callbacks(self):
        return self._request(self._control('/callbacks'), key=self.config['control_key'])

    def reply_keyboard(self, chat_id):
        if type(chat_id) is not int or chat_id < 1:
            raise ValueError("Invalid chat ID")
        return self._request(self._control(f"/keyboards?chat_id={chat_id}"), key=self.config["control_key"])

    def press_reply_button(self, chat_id, row, column):
        return self._request(self._control("/keyboards"), {"chat_id": chat_id, "row": row, "column": column}, self.config["control_key"])

    def messages(self, chat_id=None):
        if chat_id is not None and (type(chat_id) is not int or chat_id == 0 or abs(chat_id) > 9007199254740991):
            raise ValueError("Invalid chat ID")
        path = self._control("/messages") if chat_id is None else self._control(f"/messages?chat_id={chat_id}")
        return self._request(path, key=self.config["control_key"])

    def _group(self, path="", body=None):
        return self._request(self._control("/groups" + path), body, self.config["control_key"])

    def create_group(self, title, type, owner_id):
        if not isinstance(title, str) or not title.strip() or type not in ("group", "supergroup", "channel"):
            raise ValueError("Invalid group profile")
        return self._group(body={"title": title, "type": type, "owner_id": _positive_id(owner_id)})

    def groups(self):
        return self._group()

    def group(self, chat_id):
        return self._group(f"/{_group_id(chat_id)}")

    def attach_group(self, chat_id, bot_id):
        return self._group(f"/{_group_id(chat_id)}/attach", {"bot_id": _positive_id(bot_id)})

    def set_group_member(self, chat_id, user_id, status, *, can_send_messages=None, rights=None):
        if status not in ("member", "administrator", "left"):
            raise ValueError("Invalid group member status")
        body = {"user_id": _positive_id(user_id), "status": status}
        if can_send_messages is not None:
            body["can_send_messages"] = _enabled_flag(can_send_messages)
        if rights is not None:
            body["rights"] = rights
        return self._group(f"/{_group_id(chat_id)}/members", body)

    def group_privacy(self):
        return self._group("/privacy")

    def set_group_privacy(self, enabled):
        return self._group("/privacy", {"enabled": _enabled_flag(enabled)})

    def inject_group_message(self, chat_id, user_id, text, *, reply_to_message_id=None):
        body = {"user_id": _positive_id(user_id), "text": text}
        if reply_to_message_id is not None:
            body["reply_to_message_id"] = _positive_id(reply_to_message_id)
        return self._group(f"/{_group_id(chat_id)}/messages", body)

    def edit_group_message(self, chat_id, user_id, message_id, text):
        return self._group(f"/{_group_id(chat_id)}/edit", {"user_id": _positive_id(user_id), "message_id": _positive_id(message_id), "text": text})

    def _business(self, path, body=None):
        return self._request(self._control("/business/" + path), body, self.config["control_key"])

    def set_business_eligibility(self, enabled):
        return self._business("eligibility", {"enabled": _enabled_flag(enabled)})

    def business_eligibility(self):
        return self._business("eligibility")

    def set_business_account(self, user_id, enabled):
        return self._business("accounts", {"user_id": _positive_id(user_id), "enabled": _enabled_flag(enabled)})

    def business_accounts(self):
        return self._business("accounts")

    def set_business_connection(self, user_id, enabled, rights=None):
        body = {"user_id": _positive_id(user_id), "is_enabled": _enabled_flag(enabled)}
        if rights is not None:
            body["rights"] = rights
        return self._business("connections", body)

    def business_connections(self):
        return self._business("connections")

    def select_business_chat(self, connection_id, chat_id, enabled=True):
        return self._business("chats", {"business_connection_id": _connection_id(connection_id), "chat_id": _positive_id(chat_id), "enabled": _enabled_flag(enabled)})

    def business_chats(self):
        return self._business("chats")

    def inject_business_message(self, connection_id, chat_id, text):
        return self._business("messages", {"business_connection_id": _connection_id(connection_id), "chat_id": _positive_id(chat_id), "text": text})

    def business_messages(self, connection_id):
        return self._business("messages?" + urlencode({"business_connection_id": _connection_id(connection_id)}))

    def edit_business_customer_message(self, connection_id, chat_id, message_id, text):
        return self._business("edit", {"business_connection_id": _connection_id(connection_id), "chat_id": _positive_id(chat_id), "message_id": _positive_id(message_id), "text": text})

    def delete_business_customer_messages(self, connection_id, chat_id, message_ids):
        return self._business("delete", {"business_connection_id": _connection_id(connection_id), "chat_id": _positive_id(chat_id), "message_ids": message_ids})

    def business_reads(self, connection_id):
        return self._business("reads?" + urlencode({"business_connection_id": _connection_id(connection_id)}))

    def business_clock(self):
        return self._business("clock")

    def advance_business_clock(self, seconds):
        return self._business("clock", {"advance_seconds": _positive_id(seconds)})

    def allow_webhook(self, url):
        if not isinstance(url, str):
            raise ValueError("Invalid webhook URL")
        return self._request(self._control("/webhook/allow"), {"url": url}, self.config["control_key"])

    def webhook_authorization(self):
        return self._request(self._control("/webhook/allow"), key=self.config["control_key"])

    def set_webhook(self, url, **options):
        if not isinstance(url, str) or not url:
            raise ValueError("Invalid webhook URL")
        return self.bot_api("setWebhook", url=url, **options)

    def webhook_info(self):
        return self.bot_api("getWebhookInfo")

    def delete_webhook(self, drop_pending_updates=False):
        return self.bot_api("deleteWebhook", drop_pending_updates=_enabled_flag(drop_pending_updates))

    def _media(self, kind, data, filename, fields, incoming):
        self._ensure()
        body, content_type = _multipart(kind, data, filename, fields)
        path = self._control("/" + ("photos" if kind == "photo" else "documents")) if incoming else "/bot" + self.token + "/" + ("sendPhoto" if kind == "photo" else "sendDocument")
        return self._request_once(path, body, self.config["control_key"] if incoming else None, content_type=content_type)

    def inject_document(self, data, filename, *, user_id=None, caption=None):
        return self._media("document", data, filename, {"user_id": _positive_id(user_id) if user_id is not None else None, "caption": _media_caption(caption)}, True)

    def inject_photo(self, data, filename, *, user_id=None, caption=None):
        return self._media("photo", data, filename, {"user_id": _positive_id(user_id) if user_id is not None else None, "caption": _media_caption(caption)}, True)

    def send_document(self, chat_id, data, filename, *, caption=None):
        return self._media("document", data, filename, {"chat_id": _positive_id(chat_id), "caption": _media_caption(caption)}, False)

    def send_photo(self, chat_id, data, filename, *, caption=None):
        return self._media("photo", data, filename, {"chat_id": _positive_id(chat_id), "caption": _media_caption(caption)}, False)

    def get_file(self, file_id):
        return self.bot_api("getFile", file_id=_local_file_id(file_id))

    def download_file(self, file_id):
        info = self.get_file(file_id)
        path = ("photos/" if file_id.startswith("sandbox-photo-") else "documents/") + file_id
        size = info.get("file_size")
        if info.get("file_id") != file_id or info.get("file_path") != path or type(size) is not int or not 1 <= size <= 1048576:
            raise RuntimeError("Invalid sandbox file metadata")
        data = self._request_once("/file/bot" + self.token + "/" + path, raw_file=True)
        if len(data) != size:
            raise RuntimeError("Incomplete sandbox file")
        return data

    def _album(self, items, fields, incoming):
        self._ensure()
        files, media = _album_parts(items, incoming)
        if not files:
            return self.bot_api("sendMediaGroup", **fields, media=media)
        body, content_type = _multipart_files(files, {**fields, "media": json.dumps(media)})
        path = self._control("/media-groups") if incoming else "/bot" + self.token + "/sendMediaGroup"
        return self._request_once(path, body, self.config["control_key"] if incoming else None, content_type=content_type)

    def inject_media_group(self, items, *, user_id=None):
        return self._album(items, {"user_id": _positive_id(user_id) if user_id is not None else None}, True)

    def send_media_group(self, chat_id, items):
        return self._album(items, {"chat_id": _positive_id(chat_id)}, False)

    def _mini_app(self, path, body=None):
        return self._request(self._control("/mini-app/" + path), body, self.config["control_key"])

    def mini_app_init_data(self, user_id, *, auth_date=None, start_param=None):
        fields = {"user_id": _positive_id(user_id), "auth_date": auth_date, "start_param": start_param}
        return self._mini_app("init-data", {k: v for k, v in fields.items() if v is not None})

    def allow_mini_app(self, url):
        if not isinstance(url, str):
            raise ValueError("Invalid Mini App URL")
        return self._mini_app("allow", {"url": url})

    def submit_mini_app_data(self, user_id, url, data, button_text):
        return self._mini_app("data", {"user_id": _positive_id(user_id), "url": url, "data": data, "button_text": button_text})

    def mini_app_storage(self, user_id, url, operation, **fields):
        return self._mini_app("storage", {**fields, "operation": operation, "user_id": _positive_id(user_id), "url": url})

    def mini_app_authorization(self):
        return self._mini_app("allow")

    def mini_app_launch(self, user_id, url, *, auth_date=None, start_param=None, platform=None, color_scheme=None, viewport_height=None, viewport_width=None):
        if not isinstance(url, str):
            raise ValueError("Invalid Mini App URL")
        fields = {"user_id": _positive_id(user_id), "url": url, "auth_date": auth_date, "start_param": start_param, "platform": platform, "color_scheme": color_scheme, "viewport_height": viewport_height, "viewport_width": viewport_width}
        return self._mini_app("launch", {k: v for k, v in fields.items() if v is not None})

    def _payments(self, path, body=None):
        return self._request(self._control("/payments/" + path), body, self.config["control_key"])

    def stars_balance(self, user_id):
        return self._payments("balance?user_id=" + str(_positive_id(user_id)))

    def set_stars_balance(self, user_id, balance):
        if type(balance) is not int or not 0 <= balance <= 1000000000:
            raise ValueError("Invalid Stars balance")
        return self._payments("balance", {"user_id": _positive_id(user_id), "balance": balance})

    def send_stars_invoice(self, user_id, *, title, description, payload, label, amount, start_parameter=None):
        fields = {"chat_id": _positive_id(user_id), "title": title, "description": description, "payload": payload, "currency": "XTR", "provider_token": "", "prices": [{"label": label, "amount": amount}]}
        if start_parameter is not None:
            fields["start_parameter"] = start_parameter
        return self.bot_api("sendInvoice", **fields)

    def create_stars_invoice_link(self, *, title, description, payload, label, amount, subscription_period=None):
        fields = dict(title=title, description=description, payload=payload, currency="XTR", provider_token="", prices=[{"label": label, "amount": amount}])
        if subscription_period is not None:
            if type(subscription_period) is not int or subscription_period != 2592000:
                raise ValueError("Invalid subscription period")
            fields["subscription_period"] = subscription_period
        return self.bot_api("createInvoiceLink", **fields)

    def checkout_invoice_link(self, user_id, link, app_url=None):
        fields = {"user_id": _positive_id(user_id), "link": link}
        if app_url is not None:
            fields["app_url"] = app_url
        return self._payments("link-checkout", fields)

    def invoice_link_status(self, user_id, message_id, query_id, app_url=None):
        fields = {"user_id": _positive_id(user_id), "message_id": _positive_id(message_id), "query_id": query_id}
        if app_url is not None:
            fields["app_url"] = app_url
        return self._payments("link-status", fields)

    def checkout_invoice(self, user_id, message_id):
        return self._payments("checkout", {"user_id": _positive_id(user_id), "message_id": _positive_id(message_id)})

    def answer_pre_checkout(self, query_id, ok, error_message=None):
        if not isinstance(query_id, str) or not query_id:
            raise ValueError("Invalid checkout ID")
        fields = {"pre_checkout_query_id": query_id, "ok": _enabled_flag(ok)}
        if error_message is not None:
            fields["error_message"] = error_message
        return self.bot_api("answerPreCheckoutQuery", **fields)

    def my_star_balance(self):
        return self.bot_api("getMyStarBalance")

    def refund_star_payment(self, user_id, charge_id):
        if not isinstance(charge_id, str) or not charge_id:
            raise ValueError("Invalid payment charge ID")
        return self.bot_api("refundStarPayment", user_id=_positive_id(user_id), telegram_payment_charge_id=charge_id)

    def edit_user_star_subscription(self, user_id, charge_id, is_canceled):
        if not isinstance(charge_id, str) or not charge_id:
            raise ValueError("Invalid payment charge ID")
        return self.bot_api("editUserStarSubscription", user_id=_positive_id(user_id), telegram_payment_charge_id=charge_id, is_canceled=_enabled_flag(is_canceled))

    def star_subscription(self, user_id, charge_id):
        if not isinstance(charge_id, str) or not charge_id:
            raise ValueError("Invalid payment charge ID")
        return self._payments("subscription", {"user_id": _positive_id(user_id), "telegram_payment_charge_id": charge_id})

    def set_star_subscription_auto_renew(self, user_id, charge_id, auto_renew):
        if not isinstance(charge_id, str) or not charge_id:
            raise ValueError("Invalid payment charge ID")
        return self._payments("subscription", {"user_id": _positive_id(user_id), "telegram_payment_charge_id": charge_id, "auto_renew": _enabled_flag(auto_renew)})

    def star_transactions(self, *, offset=None, limit=None):
        return self.bot_api("getStarTransactions", **{k: v for k, v in {"offset": offset, "limit": limit}.items() if v is not None})

    def payment_clock(self):
        return self._payments("clock")

    def advance_payment_clock(self, seconds):
        return self._payments("clock", {"advance_seconds": _positive_id(seconds)})

    def list_bots(self):
        return self._request("/sandbox/v1/bots", key=self.config["control_key"])

    def create_bot(self, first_name, username):
        result = self._request("/sandbox/v1/bots", {"first_name": first_name, "username": username}, self.config["control_key"])
        return Sandbox.attach({**self.config, "bot_token": result["bot_token"]})

    def for_bot(self, bot_id):
        if type(bot_id) is not int or not 123456 <= bot_id <= 123487:
            raise ValueError("Invalid bot ID")
        result = self._request(f"/sandbox/v1/bots/{bot_id}", key=self.config["control_key"])
        return Sandbox.attach({**self.config, "bot_token": result["bot_token"]})

    def close(self):
        if not self._closed:
            self._closed = True
            _terminate(self._process)

    def __enter__(self):
        self._ensure()
        return self

    def __exit__(self, exc_type, exc, tb):
        self.close()


