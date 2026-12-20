"""Local HTTP engine. All network listeners are restricted to IPv4 loopback."""
import copy
import hmac
import http.client
import json
from .json_boundary import loads as load_wire_json
import os
import re
import secrets
import select
import socket
import sqlite3
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from .database import open_database
from .tracing import canonical_method
from urllib.parse import parse_qs, urlsplit


def set_text_entities(message, commands=False):
    """Populate plain-text entities using Telegram UTF-16 coordinates."""
    text = message["text"]
    entities = []
    command = commands and re.match(r"^(/[A-Za-z0-9_]{1,32}(?:@[A-Za-z0-9_]{1,32})?)(?:\s|$)", text)
    if command:
        entities.append({"type": "bot_command", "offset": 0, "length": len(command[1])})
    for match in re.finditer(r'(?<![\w])https?://[^\s<>"\x00-\x1f]+', text, re.IGNORECASE):
        url = match[0].rstrip(".,!?;:")
        while url and url[-1] in ")]}":
            opening = {")": "(", "]": "[", "}": "{"}[url[-1]]
            if url.count(url[-1]) <= url.count(opening):
                break
            url = url[:-1].rstrip(".,!?;:")
        try:
            parsed = urlsplit(url)
            if not parsed.hostname or "\\" in url or parsed.hostname.startswith("."):
                continue
            if parsed.port is not None and not 0 <= parsed.port <= 65535:
                continue
        except ValueError:
            continue
        offset = len(text[:match.start()].encode("utf-16-le")) // 2
        length = len(url.encode("utf-16-le")) // 2
        entities.append({"type": "url", "offset": offset, "length": length})
    if entities:
        message["entities"] = entities
    else:
        message.pop("entities", None)


class LocalHTTPServer(ThreadingHTTPServer):
    request_queue_size = 128
    daemon_threads = True

    def __init__(self, address, handler):
        self.slots = threading.BoundedSemaphore(64)
        super().__init__(address, handler)

    def get_request(self):
        sock, address = super().get_request()
        sock.settimeout(5)
        return sock, address

    def process_request(self, request, client_address):
        if not self.slots.acquire(blocking=False):
            self.shutdown_request(request)
            return
        try:
            super().process_request(request, client_address)
        except BaseException:
            self.slots.release()
            raise

    def process_request_thread(self, request, client_address):
        try:
            super().process_request_thread(request, client_address)
        finally:
            self.slots.release()


def read_request_body(stream, headers, limit):
    lengths = headers.get_all("Content-Length", [])
    encodings = headers.get_all("Transfer-Encoding", [])
    if encodings:
        if lengths or len(encodings) != 1 or encodings[0].lower().strip() != "chunked":
            raise ValueError("invalid transfer encoding")
        body = bytearray()
        while True:
            line = stream.readline(1025)
            if len(line) > 1024 or not line.endswith(b"\r\n"):
                raise ValueError("invalid chunk header")
            size_text = line[:-2].split(b";", 1)[0]
            if not re.fullmatch(b"[0-9A-Fa-f]{1,16}", size_text):
                raise ValueError("invalid chunk size")
            size = int(size_text, 16)
            if len(body) + size > limit:
                raise ValueError("request body exceeds limit")
            if not size:
                if stream.readline(3) != b"\r\n":
                    raise ValueError("unsupported chunk trailers")
                return bytes(body)
            chunk = stream.read(size)
            if len(chunk) != size or stream.read(2) != b"\r\n":
                raise ValueError("incomplete chunk")
            body.extend(chunk)
    if len(lengths) > 1 or lengths and not re.fullmatch(r"[0-9]+", lengths[0]):
        raise ValueError("invalid content length")
    length = int(lengths[0]) if lengths else 0
    if length > limit:
        raise ValueError("request body exceeds limit")
    body = stream.read(length)
    if len(body) != length:
        raise ValueError("incomplete request body")
    return body


class ApiError(Exception):
    def __init__(self, status, description, **extra):
        super().__init__(description)
        self.status = status
        self.description = description
        self.extra = extra


def bad(description):
    raise ApiError(400, "Bad Request: " + description)


def clone(value):
    return copy.deepcopy(value)


def integer(value):
    if type(value) is int:
        return value
    if isinstance(value, str) and re.fullmatch(r"-?[0-9]+", value):
        return int(value)
    raise ValueError("invalid integer")


def boolean(value):
    if type(value) is bool:
        return value
    if value in ("true", "1"):
        return True
    if value in ("false", "0"):
        return False
    raise ValueError("invalid boolean")


def valid_text(text):
    return isinstance(text, str) and bool(text.strip()) and len(text) <= 4096


def new_state():
    return {
        "bot": {"id": 123456, "is_bot": True, "first_name": "Sandbox Bot", "username": "sandbox_fixture_bot"},
        "accounts": {"100001": {"user": {"id": 100001, "is_bot": False, "first_name": "Test User"}, "started": True, "blocked": False}},
        "messages": [], "updates": [], "next_message": 0, "next_update": 0,
        "next_user": 100001, "allowed_updates": [], "snapshots": {},
        "faults": {}, "callbacks": [], "commands": {}, "profile": {},
        "keyboards": {}, "next_callback": 0,
        "cloud_storage": {},
        "documents": {},
        "payments": {"balances": {}, "invoices": {}, "links": {}, "merchant": 0, "next_query": 0, "next_link": 0, "clock": 0},
        "groups": {}, "next_group": 0, "group_privacy": False,
    }


class LocalEngine:
    def __init__(self, database_path=None):
        self.lock = threading.RLock()
        self.changed = threading.Condition(self.lock)
        self.polling = False
        self.poll_cancelled = None
        self.closed = False
        self.db = None
        self.revision = None
        self.last_payload = None
        self.state = new_state()
        self.tokens = {"123456": "123456:" + secrets.token_hex(24)}
        if database_path is not None:
            self.db, row = open_database(database_path)
            try:
                if row:
                    self.revision, self.last_payload = row[1], row[2]
                    self.state = json.loads(self.last_payload)
                    if not isinstance(self.state, dict) or "bot" not in self.state or "accounts" not in self.state:
                        raise ValueError("Invalid Python sandbox database state")
                    credentials = self.state.pop("_credentials", {})
                    if not isinstance(credentials, dict) or any(
                            not isinstance(bot_id, str) or not bot_id.isdigit()
                            or not isinstance(token, str)
                            or not re.fullmatch(re.escape(bot_id) + r":[a-f0-9]{48}", token)
                            for bot_id, token in credentials.items()):
                        raise ValueError("Invalid Python sandbox database credentials")
                    valid_bot_ids = {"123456", *(str(bot_id) for bot_id in self.state.get("partitions", {}))}
                    if not set(credentials).issubset(valid_bot_ids):
                        raise ValueError("Invalid Python sandbox database credentials")
                    self.tokens.update(credentials)
                    self.state["snapshots"] = {}
                    self.state["faults"] = {}
            except BaseException:
                self.db.close()
                raise
        self.token = self.tokens["123456"]
        self.key = secrets.token_hex(24)
        self.root = self
        self.mini_app_allowed = ""
        self.webhook_allowed = ""
        self.webhook = None
        self.traces = []
        self.trace_seq = 0
        self.active_fault_delays = 0
        self.partitions = {123456: self}
        for bot_id, state in self.state.pop("partitions", {}).items():
            self.partitions[int(bot_id)] = self._partition(int(bot_id), state)
        from .business import reconcile_shared_owners
        reconcile_shared_owners(self)
        self._save()
        engine = self

        class Handler(BaseHTTPRequestHandler):
            protocol_version = "HTTP/1.0"

            def parse_request(self):
                stream = self.rfile

                class LimitedHeaders:
                    remaining = 16384

                    def readline(self, limit=-1):
                        line = stream.readline(min(limit, self.remaining + 1) if limit >= 0 else self.remaining + 1)
                        self.remaining -= len(line)
                        if self.remaining < 0:
                            raise http.client.LineTooLong("headers")
                        return line

                self.rfile = LimitedHeaders()
                try:
                    result = super().parse_request()
                finally:
                    self.rfile = stream
                if result:
                    self.connection.settimeout(10)
                return result

            def log_message(self, *args):
                pass

            def do_GET(self):
                self.handle_request()

            def do_POST(self):
                self.handle_request()

            def handle_request(self):
                def cancelled():
                    try:
                        readable, _, _ = select.select([self.connection], [], [], 0)
                        return bool(readable) and self.connection.recv(1, socket.MSG_PEEK) == b""
                    except OSError:
                        return True
                try:
                    expected = "127.0.0.1:" + str(self.server.server_port)
                    host = self.headers.get("Host")
                    if len(self.headers.get_all("Host", [])) != 1 or host not in (expected, "localhost:" + str(self.server.server_port)):
                        raise ApiError(403, "Forbidden")
                    origins = self.headers.get_all("Origin", [])
                    if origins and (len(origins) != 1 or origins[0] != "http://" + host):
                        raise ApiError(403, "Forbidden: cross-origin request")
                    content_type = self.headers.get("Content-Type", "")
                    multipart = content_type.startswith("multipart/form-data;")
                    limit = 12 * 1024 * 1024 if multipart else 65536
                    lengths = self.headers.get_all("Content-Length", [])
                    # Consume a bounded oversized body so clients can receive the error
                    # without a TCP reset while they are still sending it.
                    if (len(lengths) == 1 and re.fullmatch(r"[0-9]{1,9}", lengths[0])
                            and limit < int(lengths[0]) <= limit + 2 * 1024 * 1024):
                        remaining = int(lengths[0])
                        deadline = time.monotonic() + 0.5
                        while remaining and time.monotonic() < deadline:
                            self.connection.settimeout(max(0.001, deadline - time.monotonic()))
                            chunk = self.rfile.read1(min(65536, remaining))
                            if not chunk:
                                break
                            remaining -= len(chunk)
                        raise ValueError("request body exceeds limit")
                    raw = read_request_body(self.rfile, self.headers, limit)
                    path = urlsplit(self.path)
                    if self.command == "GET" and path.path.startswith("/file/bot"):
                        from .media import download
                        data = download(engine, path.path, path.query)
                        self.send_response(200)
                        self.send_header("Content-Type", "application/octet-stream")
                        self.send_header("Content-Length", str(len(data)))
                        self.security_headers()
                        self.end_headers()
                        self.wfile.write(data)
                        return
                    if self.command == "GET" and path.path == "/":
                        self.send_response(303)
                        self.send_header("Location", "/studio/")
                        self.send_header("Content-Length", "0")
                        self.end_headers()
                        return
                    assets = {"/studio/": ("index.html", "text/html; charset=utf-8"),
                              "/studio/app.js": ("app.js", "text/javascript; charset=utf-8"),
                              "/studio/style.css": ("style.css", "text/css; charset=utf-8"),
                              "/studio/brand.css": ("brand.css", "text/css; charset=utf-8"),
                              "/studio/logo.svg": ("logo.svg", "image/svg+xml")}
                    if self.command == "GET" and path.path in assets:
                        name, content_type = assets[path.path]
                        data = (Path(__file__).parent / "studio" / name).read_bytes()
                        self.send_response(200)
                        self.send_header("Content-Type", content_type)
                        self.send_header("Content-Length", str(len(data)))
                        self.security_headers()
                        self.end_headers()
                        self.wfile.write(data)
                        return
                    query = (parse_qs(path.query, keep_blank_values=True, strict_parsing=True, errors="strict")
                             if path.query else {})
                    if any(len(v) != 1 for v in query.values()):
                        bad("invalid parameters")
                    params = {k: v[0] for k, v in query.items()}
                    if raw:
                        if multipart:
                            from .media import parse_multipart, MEDIA_METHODS
                            if params:
                                bad("invalid parameters")
                            params = parse_multipart(content_type, raw)
                            if "method" in params:
                                method = canonical_method(path.path.rsplit("/", 1)[-1])
                                if (not path.path.startswith("/bot") or method not in (MEDIA_METHODS.keys() | {"sendMediaGroup"})
                                        or canonical_method(params.pop("method")) != method):
                                    bad("invalid multipart method")
                        elif content_type.startswith("application/x-www-form-urlencoded"):
                            form = parse_qs(raw.decode("utf-8"), keep_blank_values=True, errors="strict")
                            if any(len(v) != 1 or k in params for k, v in form.items()):
                                bad("invalid parameters")
                            params.update({k: v[0] for k, v in form.items()})
                        else:
                            if params:
                                bad("invalid parameters")
                            params = load_wire_json(raw.decode("utf-8"))
                            if not isinstance(params, dict):
                                bad("invalid parameters")
                    result = engine.dispatch(self.command, path.path, params, self.headers, cancelled=cancelled)
                    self.respond(200, {"ok": True, "result": result})
                except ApiError as exc:
                    self.respond(exc.status, {"ok": False, "error_code": exc.status, "description": exc.description, **exc.extra})
                except (ValueError, UnicodeError, json.JSONDecodeError, OverflowError):
                    self.respond(400, {"ok": False, "error_code": 400, "description": "Bad Request: invalid parameters"})
                except (BrokenPipeError, ConnectionResetError, TimeoutError):
                    pass
                except Exception:
                    self.respond(500, {"ok": False, "error_code": 500, "description": "Sandbox internal error"})

            def respond(self, status, value):
                data = json.dumps(value, ensure_ascii=False, separators=(",", ":")).encode("utf-8")
                self.send_response(status)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(data)))
                self.security_headers()
                self.end_headers()
                self.wfile.write(data)

            def security_headers(self):
                self.send_header("Cache-Control", "no-store")
                self.send_header("X-Content-Type-Options", "nosniff")
                self.send_header("X-Frame-Options", "DENY")
                self.send_header("Referrer-Policy", "no-referrer")
                self.send_header("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")

        self.server = LocalHTTPServer(("127.0.0.1", 0), Handler)
        self.config = dict(protocol_version=1, api_root="http://127.0.0.1:" + str(self.server.server_port),
                           bot_token=self.token, control_key=self.key)
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()

    def _save(self):
        root = self.root
        if root.db is not None:
            def durable(state):
                return {k: v for k, v in state.items() if k not in ("snapshots", "faults")}
            payload = {**durable(root.state), "partitions": {str(k): durable(v.state) for k, v in root.partitions.items() if v is not root}}
            payload["_credentials"] = dict(root.tokens)
            serialized = json.dumps(payload, ensure_ascii=False)
            if serialized == root.last_payload:
                return
            if len(serialized.encode("utf-8")) > 67108864:
                raise sqlite3.OperationalError("Sandbox state exceeds size limit")
            with root.db:
                if root.revision is None:
                    root.db.execute("INSERT INTO sandbox_state VALUES (1, 1, 0, ?)", (serialized,))
                    revision = 0
                else:
                    result = root.db.execute("UPDATE sandbox_state SET payload=?, revision=revision+1 WHERE id=1 AND revision=?",
                                             (serialized, root.revision))
                    if result.rowcount != 1:
                        raise sqlite3.OperationalError("Stale sandbox database revision")
                    revision = root.revision + 1
            root.revision = revision
            root.last_payload = serialized

    def _partition(self, bot_id, state):
        child = object.__new__(LocalEngine)
        child.root = self
        child.state = state
        child.state["bot"]["id"] = bot_id
        child.token = self.tokens.setdefault(str(bot_id), str(bot_id) + ":" + secrets.token_hex(24))
        child.key = self.key
        child.lock = self.lock
        child.changed = self.changed
        child.closed = False
        child.polling = False
        child.poll_cancelled = None
        child.mini_app_allowed = ""
        child.webhook_allowed = ""
        child.webhook = None
        child.traces = []
        child.trace_seq = 0
        child.active_fault_delays = 0
        child.state["snapshots"] = {}
        child.state["faults"] = {}
        return child

    def close(self):
        with self.changed:
            if self.closed:
                return
            self.closed = True
            for partition in self.partitions.values():
                partition.closed = True
                if partition.webhook:
                    partition.webhook["stop"].set()
                    partition.webhook = None
            self.changed.notify_all()
        self.server.shutdown()
        self.server.server_close()
        self.thread.join(timeout=5)
        with self.lock:
            if self.db:
                self.db.close()
                self.db = None

    def message(self, sender, chat, text):
        self.state["next_message"] += 1
        msg = {"message_id": self.state["next_message"], "from": clone(sender),
               "chat": clone(chat), "date": int(time.time()), "text": text}
        set_text_entities(msg, commands=not sender.get("is_bot"))
        self.state["messages"].append(msg)
        return msg

    def enqueue(self, kind, value):
        allowed = self.state["allowed_updates"]
        if allowed and kind not in allowed:
            return
        self.state["next_update"] += 1
        self.state["updates"].append({"update_id": self.state["next_update"], kind: clone(value)})
        self.changed.notify_all()

    @staticmethod
    def chat(account):
        user = account["user"]
        chat = {"id": user["id"], "type": "private", "first_name": user["first_name"]}
        if user.get("username"):
            chat["username"] = user["username"]
        return chat

    def dispatch(self, verb, path, p, headers, cancelled=None):
        if path == "/health" and verb == "GET":
            return {"status": "ready", "protocol_version": 1}
        with self.changed:
            partitions = dict(self.root.partitions)
            before = {k: clone(v.state) for k, v in partitions.items()}
            try:
                return self._dispatch(verb, path, p, headers, cancelled)
            except (sqlite3.Error, OSError):
                self.root.partitions = partitions
                for k, state in before.items():
                    partitions[k].state = state
                raise ApiError(503, "Sandbox state could not be saved; reopen database") from None

    def _dispatch(self, verb, path, p, headers, cancelled=None):
            if path.startswith("/sandbox/v1/"):
                auth = (headers.get_all("Authorization", []) if hasattr(headers, "get_all")
                        else [headers.get("Authorization", "")])
                if len(auth) != 1 or not hmac.compare_digest(auth[0].encode("utf-8"), ("Bearer " + self.key).encode()):
                    raise ApiError(401, "Unauthorized")
                route = path[len("/sandbox/v1"):]
                scoped = re.fullmatch(r"/bots/([0-9]+)(/.*)?", route)
                if scoped:
                    target = self.root.partitions.get(int(scoped[1]))
                    if target is None:
                        raise ApiError(404, "Sandbox bot not found")
                    result = ({"bot": target.state["bot"], "bot_token": target.token}
                              if not scoped[2] else target.control(verb, scoped[2], p))
                else:
                    result = self.control(verb, route, p)
            elif path.startswith("/bot"):
                parts = path[4:].split("/")
                if len(parts) != 2:
                    raise ApiError(404, "Not Found")
                token, method = parts
                method = canonical_method(method)
                target = next((b for b in self.root.partitions.values()
                               if hmac.compare_digest(token.encode("utf-8"), b.token.encode())), None)
                if target is None:
                    raise ApiError(401, "Unauthorized")
                started = time.time()
                rule = clone(target.state["faults"].get(method))
                status = 200
                try:
                    result = target.bot_method(method, p, cancelled=cancelled)
                except ApiError as exc:
                    status = exc.status
                    raise
                finally:
                    from .tracing import record
                    record(target, method, verb, headers, started, status, rule, locals().get("result"))
            else:
                raise ApiError(404, "Not Found")
            if not (path.startswith("/bot") and method == "getUpdates"):
                self._save()
            return clone(result)

    def control(self, verb, path, p):
        s = self.state
        if path in ("/polls/votes", "/reactions", "/inline-queries"):
            from .interactions import control
            return control(self, verb, path, p)
        if path == "/bot-profile":
            from .profile import profile_control
            return profile_control(self, verb, p)
        if path == "/api-traces":
            if verb == "GET":
                return list(reversed(self.traces))
            if verb != "POST" or p != {"clear": True}:
                bad("invalid trace clear")
            self.traces.clear()
            return True
        if path == "/groups" or path.startswith("/groups/"):
            from .groups import group_control
            return group_control(self, verb, path, p)
        if path.startswith("/business/"):
            from .business import control
            return control(self, verb, path, p)
        if path.startswith("/payments/"):
            from .payments import payment_control
            return payment_control(self, verb, path[10:], p)
        if path.startswith("/mini-app/") or path == "/webhook/allow":
            from .features import mini_app_control, webhook_allow
            if path == "/webhook/allow":
                return webhook_allow(self, verb, p)
            return mini_app_control(self, verb, path[10:], p)
        if path in ("/documents", "/photos", "/media-groups"):
            from .media import send_media
            return send_media(self, path, p, incoming=True)
        if path in ("/scenarios/validate", "/scenarios/run"):
            if verb != "POST":
                raise ApiError(405, "Method not allowed")
            plan = self.validate_scenario(p)
            if path.endswith("/validate"):
                return plan
            if getattr(self, "scenario_running", False):
                raise ApiError(409, "Conflict: scenario already running")
            self.scenario_running = True
            try:
                cursor = s["next_message"]
                reports = []
                last = 0
                for index, step in enumerate(plan["steps"]):
                    op = step["op"]
                    report = {"index": index, "op": op, "passed": True}
                    if op == "send_message":
                        try:
                            self.control("POST", "/messages", {"user_id": step["user_id"], "text": step["text"]})
                            report["http_status"] = 200
                        except ApiError as exc:
                            report.update(http_status=exc.status, code="action_failed", passed=False)
                    elif op == "expect_message":
                        end = time.monotonic() + step.get("timeout_ms", 0) / 1000
                        while True:
                            found = next((m["message_id"] for m in s["messages"]
                                          if m["message_id"] > cursor and m["chat"]["id"] == step["user_id"]
                                          and m["from"]["is_bot"] and m.get("text") == step["text"]), 0)
                            if found:
                                cursor = last = found
                                report["message_id"] = found
                                break
                            if str(step["user_id"]) not in s["accounts"] or time.monotonic() >= end or self.closed:
                                report.update(code="user_not_found" if str(step["user_id"]) not in s["accounts"] else "message_not_found", passed=False)
                                break
                            self.changed.wait(min(0.01, max(0, end - time.monotonic())))
                    else:
                        try:
                            if op == "click_inline":
                                self.control("POST", "/callbacks", {"message_id": last, "row": step["row"], "column": step["column"]})
                            else:
                                self.control("POST", "/keyboards", {"chat_id": step["user_id"], "row": step["row"], "column": step["column"]})
                            report["http_status"] = 200
                        except ApiError as exc:
                            report.update(http_status=exc.status, code="action_failed", passed=False)
                    reports.append(report)
                    if not report["passed"]:
                        break
                return {"version": 1, "passed": all(r["passed"] for r in reports), "steps": reports}
            finally:
                self.scenario_running = False
        if path == "/messages":
            if verb == "GET":
                chat_id = integer(p["chat_id"]) if "chat_id" in p else None
                if chat_id is not None and str(chat_id) not in s["accounts"] and str(chat_id) not in s["groups"]:
                    bad("chat not found")
                return [m for m in s["messages"] if chat_id is None or m["chat"]["id"] == chat_id]
            text = p.get("text")
            if not valid_text(text):
                bad("invalid text")
            a = s["accounts"].get(str(p.get("user_id", 100001)))
            if not a:
                bad("user not found")
            if a["blocked"]:
                raise ApiError(403, "Forbidden: virtual user has blocked bot")
            if len(s["messages"]) >= 10000 or len(s["updates"]) >= 10000:
                raise ApiError(429, "Sandbox capacity reached")
            a["started"] = True
            msg = self.message(a["user"], self.chat(a), text)
            self.enqueue("message", msg)
            return msg
        if path == "/users":
            if verb == "GET":
                return sorted(s["accounts"].values(), key=lambda a: a["user"]["id"])
            name = p.get("first_name")
            if not isinstance(name, str) or not name.strip() or len(name) > 64 or set(p) - {"first_name", "username", "language_code", "is_premium"}:
                bad("invalid virtual user profile")
            if p.get("username") and not re.fullmatch(r"[A-Za-z0-9_]{5,32}", p["username"]):
                bad("invalid virtual user profile")
            if len(s["accounts"]) >= 1000:
                raise ApiError(429, "Sandbox capacity reached")
            if p.get("username") and any(a["user"].get("username", "").lower() == p["username"].lower()
                                         for b in self.root.partitions.values() for a in b.state["accounts"].values()):
                bad("username already exists")
            uid = max(b.state["next_user"] for b in self.root.partitions.values()) + 1
            if uid >= 101001:
                raise ApiError(429, "Sandbox account capacity reached")
            s["next_user"] = uid
            user = {"id": uid, "is_bot": False, "first_name": name}
            for k in ("username", "language_code", "is_premium"):
                if p.get(k):
                    user[k] = p[k]
            a = {"user": user, "started": False, "blocked": False, "shared_identity": True}
            s["accounts"][str(uid)] = a
            return a
        if re.fullmatch(r"/users/[0-9]+/attach", path) and verb == "POST":
            uid = path.split("/")[2]
            source = self.root.partitions.get(integer(p.get("source_bot_id", 0)))
            if source is None:
                raise ApiError(404, "Sandbox source bot not found")
            a = source.state["accounts"].get(uid)
            if not a:
                raise ApiError(404, "Sandbox source user not found")
            if int(uid) == 100001 or source is self:
                bad("invalid shared account source")
            existing = s["accounts"].get(uid)
            if existing:
                if not existing.get("shared_identity") or not a.get("shared_identity") or existing["user"] != a["user"]:
                    raise ApiError(409, "Sandbox legacy identity collision")
                return existing
            a["shared_identity"] = True
            member = {"user": clone(a["user"]), "started": False, "blocked": False, "shared_identity": True}
            s["accounts"][uid] = member
            from .business import state as business_state
            if source.state.get("business", {}).get("owners", {}).get(uid):
                business_state(self)["owners"][uid] = True
            s["next_user"] = max(s["next_user"], int(uid))
            return member
        if re.fullmatch(r"/users/[0-9]+/settings", path) and verb == "POST":
            a = s["accounts"].get(path.split("/")[2])
            if not a:
                bad("user not found")
            if not p or set(p) - {"blocked", "is_premium"} or any(type(v) is not bool for v in p.values()):
                bad("invalid account settings")
            if "blocked" in p:
                a["blocked"] = p["blocked"]
            if "is_premium" in p:
                targets = [a]
                if a.get("shared_identity"):
                    targets = [b.state["accounts"][path.split("/")[2]] for b in self.root.partitions.values()
                               if path.split("/")[2] in b.state["accounts"] and b.state["accounts"][path.split("/")[2]].get("shared_identity")]
                for target in targets:
                    if p["is_premium"]:
                        target["user"]["is_premium"] = True
                    else:
                        target["user"].pop("is_premium", None)
            return clone(a)
        if path == "/faults":
            if verb == "GET":
                return sorted(s["faults"].values(), key=lambda x: x["method"])
            if p == {"clear": True}:
                s["faults"].clear()
                return True
            method, kind, count = p.get("method"), p.get("kind"), p.get("count")
            from .tracing import METHODS
            if not isinstance(method, str) or method not in METHODS or kind not in ("error", "delay", "rate_limit") or type(count) is not int or not 1 <= count <= 100:
                bad("invalid fault method or count")
            field, low, high = {"error": ("status", 500, 503), "delay": ("delay_ms", 1, 2000), "rate_limit": ("retry_after", 1, 60)}[kind]
            if type(p.get(field)) is not int or not low <= p[field] <= high or (kind == "error" and p[field] not in (500, 503)) or set(p) != {"method", "kind", "count", field}:
                bad("invalid fault rule")
            if method in s["faults"]:
                raise ApiError(409, "Conflict: fault rule already exists")
            s["faults"][method] = clone(p)
            return p
        if path == "/callbacks":
            if verb == "GET":
                return s["callbacks"]
            mid = integer(p.get("message_id"))
            row, col = integer(p.get("row")), integer(p.get("column"))
            if mid < 1 or row < 0 or col < 0:
                bad("invalid button coordinates")
            msg = next((m for m in s["messages"] if m["message_id"] == mid and m["from"]["is_bot"]), None)
            rows = (msg or {}).get("reply_markup", {}).get("inline_keyboard", [])
            if row >= len(rows) or col >= len(rows[row]):
                bad("button not found")
            account = s["accounts"].get(str(msg["chat"]["id"]))
            if not account or not account["started"] or account["blocked"]:
                raise ApiError(403, "Forbidden: virtual user cannot interact with bot")
            s["next_callback"] += 1
            cid = "callback-" + str(s["next_callback"])
            query = {"id": cid, "from": clone(account["user"]), "message": clone(msg),
                     "chat_instance": "sandbox-private-" + str(msg["chat"]["id"]), "data": rows[row][col]["callback_data"]}
            s["callbacks"].append({"id": cid, "answered": False, "show_alert": False})
            self.enqueue("callback_query", query)
            return query
        if path == "/keyboards":
            uid = integer(p.get("chat_id"))
            if str(uid) not in s["accounts"]:
                bad("chat not found")
            keyboard = s["keyboards"].get(str(uid))
            if verb == "GET":
                return keyboard
            row, col = integer(p.get("row")), integer(p.get("column"))
            a = s["accounts"][str(uid)]
            if not a["started"] or a["blocked"]:
                raise ApiError(403, "Forbidden: virtual user cannot interact with bot")
            rows = (keyboard or {}).get("keyboard", [])
            if row < 0 or col < 0 or row >= len(rows) or col >= len(rows[row]):
                bad("button not found")
            msg = self.message(a["user"], self.chat(a), rows[row][col])
            if keyboard["one_time_keyboard"]:
                keyboard["hidden"] = not keyboard["hidden"]
            self.enqueue("message", msg)
            return msg
        if path == "/snapshots":
            if self is not self.root:
                raise ApiError(404, "Unknown control method")
            snapshots = s["snapshots"]
            if verb == "GET":
                return [{"name": k, "bytes": len(json.dumps(v).encode())} for k, v in sorted(snapshots.items())]
            action, name = p.get("action"), p.get("name")
            if action not in ("create", "restore", "delete") or not isinstance(name, str) or not re.fullmatch(r"[A-Za-z0-9_-]{1,64}", name):
                bad("invalid snapshot operation")
            if action == "create":
                if any(b.polling or b.webhook or b.active_fault_delays or getattr(b, "scenario_running", False)
                       for b in self.root.partitions.values()):
                    raise ApiError(409, "Conflict: stop all polling, webhook delivery and delayed requests first")
                if name in snapshots:
                    raise ApiError(409, "Conflict: snapshot name already exists")
                if len(snapshots) >= 4:
                    raise ApiError(429, "Sandbox snapshot capacity reached")
                payload = {str(i): clone({k: v for k, v in b.state.items() if k != "snapshots"})
                           for i, b in self.root.partitions.items()}
                snapshots[name] = payload
                return {"name": name, "bytes": len(json.dumps(payload).encode())}
            if name not in snapshots:
                raise ApiError(404, "Snapshot not found")
            if action == "delete":
                del snapshots[name]
            else:
                if any(b.polling or b.webhook or b.active_fault_delays or getattr(b, "scenario_running", False)
                       for b in self.root.partitions.values()):
                    raise ApiError(409, "Conflict: stop all polling first")
                payload = snapshots[name]
                if set(payload) != {str(i) for i in self.root.partitions}:
                    raise ApiError(409, "Conflict: snapshot bot topology changed")
                for i, b in self.root.partitions.items():
                    b.state = clone(payload[str(i)])
                    b.state["snapshots"] = snapshots if b is self else {}
                    b.state["faults"] = {}
                    b.mini_app_allowed = ""
                    b.webhook_allowed = ""
                from .business import reconcile_shared_owners
                reconcile_shared_owners(self.root)
            return True
        if path == "/bots":
            if verb == "GET":
                return [b.state["bot"] for _, b in sorted(self.root.partitions.items())]
            name, username = p.get("first_name"), p.get("username")
            if not isinstance(name, str) or not name.strip() or len(name) > 64 or not isinstance(username, str) or not re.fullmatch(r"[A-Za-z0-9_]{5,32}", username) or not username.lower().endswith("bot"):
                bad("invalid bot profile")
            if any(b.state["bot"]["username"].lower() == username.lower() for b in self.root.partitions.values()):
                bad("username already exists")
            if len(self.root.partitions) >= 32:
                raise ApiError(429, "Sandbox bot capacity reached")
            bot_id = max(self.root.partitions) + 1
            state = new_state()
            state["bot"].update(id=bot_id, first_name=name, username=username)
            child = self.root._partition(bot_id, state)
            self.root.partitions[bot_id] = child
            return {"bot": child.state["bot"], "bot_token": child.token}
        raise ApiError(404, "Unknown control method")

    @staticmethod
    def validate_scenario(p):
        if set(p) != {"version", "steps"} or p["version"] != 1 or not isinstance(p["steps"], list) or not 1 <= len(p["steps"]) <= 32:
            bad("invalid scenario")
        matched = False
        total = 0
        for step in p["steps"]:
            if not isinstance(step, dict):
                bad("invalid scenario")
            op = step.get("op")
            if op in ("send_message", "expect_message"):
                allowed = {"op", "user_id", "text"} | ({"timeout_ms"} if op == "expect_message" else set())
                if set(step) - allowed or type(step.get("user_id")) is not int or not 0 < step["user_id"] <= 9007199254740991 or not valid_text(step.get("text")):
                    bad("invalid scenario")
                timeout = step.get("timeout_ms", 0)
                if type(timeout) is not int or not 0 <= timeout <= 2000:
                    bad("invalid scenario")
                total += timeout
                matched |= op == "expect_message"
            elif op in ("click_inline", "press_reply"):
                keys = {"op", "row", "column"} | ({"user_id"} if op == "press_reply" else set())
                if set(step) != keys or (op == "click_inline" and not matched):
                    bad("invalid scenario")
                if type(step["row"]) is not int or not 0 <= step["row"] < 100 or type(step["column"]) is not int or not 0 <= step["column"] < 8:
                    bad("invalid scenario")
                if op == "press_reply" and (type(step["user_id"]) is not int or step["user_id"] < 1):
                    bad("invalid scenario")
            else:
                bad("invalid scenario")
        if total > 10000:
            bad("invalid scenario")
        return p

    def bot_method(self, method, p, cancelled=None):
        s = self.state
        rule = s["faults"].get(method)
        if rule:
            rule["count"] -= 1
            if not rule["count"]:
                del s["faults"][method]
            self._save()
            if rule["kind"] == "error":
                raise ApiError(rule["status"], "Sandbox injected temporary Bot API failure")
            if rule["kind"] == "rate_limit":
                raise ApiError(429, "Too Many Requests: retry after " + str(rule["retry_after"]), parameters={"retry_after": rule["retry_after"]})
            self.active_fault_delays += 1
            try:
                end = time.monotonic() + rule["delay_ms"] / 1000
                while not self.closed and time.monotonic() < end:
                    self.changed.wait(max(0, end - time.monotonic()))
            finally:
                self.active_fault_delays -= 1
        from .validation import validate_bot_shape
        validate_bot_shape(method, p)
        if method in ("sendPoll", "stopPoll", "setMessageReaction", "answerInlineQuery"):
            from .interactions import bot_method
            return bot_method(self, method, p)
        if method in ("sendChatAction", "sendLocation", "sendContact", "sendVenue", "forwardMessage", "copyMessage", "forwardMessages", "copyMessages"):
            from .messages_extra import send
            return send(self, method, p)
        from .media import MEDIA_METHODS
        if method in MEDIA_METHODS or method in ("sendMediaGroup", "getFile", "editMessageCaption"):
            from .media import media_bot
            return media_bot(self, method, p)
        if method in ("sendInvoice", "createInvoiceLink", "answerPreCheckoutQuery", "getMyStarBalance",
                      "refundStarPayment", "getStarTransactions", "editUserStarSubscription"):
            from .payments import payment_bot
            return payment_bot(self, method, p)
        if method in ("getBusinessConnection", "readBusinessMessage", "deleteBusinessMessages") or method in ("sendMessage", "editMessageText") and "business_connection_id" in p:
            from .business import bot_method
            return bot_method(self, method, p)
        if method in ("getChat", "getChatMember", "getChatMemberCount", "getChatAdministrators", "banChatMember",
                      "unbanChatMember", "restrictChatMember", "promoteChatMember", "setChatPermissions",
                      "setChatTitle", "setChatDescription", "leaveChat", "deleteMessages") or method in ("sendMessage", "editMessageText", "deleteMessage") and str(p.get("chat_id", "")).startswith("-"):
            from .groups import group_bot
            return group_bot(self, method, p)
        if method == "getMe":
            from .profile import effective_bot
            return {**effective_bot(self), "can_join_groups": True, "can_connect_to_business": s.get("business", {}).get("eligible", False),
                    "can_read_all_group_messages": not s["group_privacy"], "supports_guest_queries": False,
                    "supports_inline_queries": False, "needs_inline_query_location": False, "has_main_web_app": False,
                    "has_topics_enabled": False, "allows_users_to_create_topics": False, "has_topic_sidebar": False,
                    "can_manage_bots": False, "supports_join_request_queries": False}
        if method == "sendMessage":
            if set(p) - {"chat_id", "text", "reply_markup", "reply_parameters", "reply_to_message_id", "allow_sending_without_reply", "parse_mode", "entities"}:
                bad("unsupported sendMessage parameter")
            uid = integer(p.get("chat_id", 0))
            from .formatting import format_text, assign
            text, entities = format_text(p)
            a = s["accounts"].get(str(uid))
            if not a:
                bad("chat not found")
            if not a["started"] or a["blocked"]:
                raise ApiError(403, "Forbidden: bot cannot send to this user")
            if len(s["messages"]) >= 10000:
                raise ApiError(429, "Sandbox capacity reached")
            markup, keyboard, remove = self.parse_markup(p.get("reply_markup")) if "reply_markup" in p else (None, None, False)
            reply = p.get("reply_parameters")
            if isinstance(reply, str):
                reply = load_wire_json(reply)
            if reply is not None and ("reply_to_message_id" in p or "allow_sending_without_reply" in p or not isinstance(reply, dict) or set(reply) - {"message_id", "allow_sending_without_reply"}):
                bad("invalid or unsupported reply parameters")
            reply_id = integer((reply or {}).get("message_id", p.get("reply_to_message_id", 0)))
            allow = (reply or {}).get("allow_sending_without_reply", p.get("allow_sending_without_reply", False))
            if type(allow) is not bool or (reply is not None or "reply_to_message_id" in p) and reply_id < 1:
                bad("invalid or unsupported reply parameters")
            parent = next((m for m in s["messages"] if m["message_id"] == reply_id and m["chat"]["id"] == uid), None)
            if reply_id and parent is None and not allow:
                bad("message to reply not found")
            from .profile import effective_bot
            msg = self.message(effective_bot(self), self.chat(a), text)
            assign(msg, entities)
            if markup:
                msg["reply_markup"] = markup
            if parent:
                msg["reply_to_message"] = {k: clone(v) for k, v in parent.items() if k != "reply_to_message"}
            if keyboard:
                s["keyboards"][str(uid)] = keyboard
            if remove:
                s["keyboards"].pop(str(uid), None)
            return msg
        if method == "answerCallbackQuery":
            if set(p) - {"callback_query_id", "text", "show_alert", "cache_time"} or not isinstance(p.get("text", ""), str) or len(p.get("text", "")) > 200 or type(p.get("show_alert", False)) is not bool or integer(p.get("cache_time", 0)) != 0:
                bad("invalid or unsupported callback answer")
            item = next((c for c in s["callbacks"] if c["id"] == p.get("callback_query_id")), None)
            if item is None:
                bad("callback query not found")
            item.update(answered=True, show_alert=p.get("show_alert", False))
            if p.get("text"):
                item["text"] = p["text"]
            return True
        if method in ("editMessageText", "editMessageReplyMarkup", "deleteMessage"):
            chat, mid = integer(p.get("chat_id", 0)), integer(p.get("message_id", 0))
            index = next((i for i, m in enumerate(s["messages"]) if m["message_id"] == mid and m["chat"]["id"] == chat), -1)
            if index < 0:
                bad("message not found")
            msg = clone(s["messages"][index])
            if method == "deleteMessage":
                del s["messages"][index]
                return True
            if not msg["from"]["is_bot"]:
                bad("message cannot be edited")
            if method == "editMessageText":
                from .formatting import format_text, assign
                msg["text"], entities = format_text(p)
                assign(msg, entities)
            markup, keyboard, remove = self.parse_markup(p["reply_markup"]) if "reply_markup" in p else (None, None, False)
            if keyboard or remove:
                bad("unsupported reply markup")
            if (msg.get("reply_markup") == markup and msg.get("text") == s["messages"][index].get("text")
                    and msg.get("entities") == s["messages"][index].get("entities")):
                bad("message is not modified")
            msg.pop("reply_markup", None)
            if markup:
                msg["reply_markup"] = markup
            msg["edit_date"] = int(time.time())
            s["messages"][index] = msg
            return msg
        if method == "getUpdates":
            if set(p) - {"offset", "limit", "timeout", "allowed_updates"}:
                bad("unsupported parameter")
            offset, limit, timeout = (integer(p.get(k, d)) for k, d in (("offset", 0), ("limit", 100), ("timeout", 0)))
            if not 1 <= limit <= 100 or not 0 <= timeout <= 50:
                bad("invalid offset, limit or timeout (0-50 seconds)")
            allowed = p.get("allowed_updates")
            if isinstance(allowed, str):
                allowed = load_wire_json(allowed)
            if allowed is not None and (not isinstance(allowed, list) or any(not isinstance(x, str) or not x for x in allowed)):
                bad("invalid allowed_updates")
            if self.webhook:
                raise ApiError(409, "Conflict: webhook is active")
            if self.polling and self.poll_cancelled and self.poll_cancelled():
                until = time.monotonic() + .25
                while self.polling and time.monotonic() < until:
                    self.changed.wait(max(0, until - time.monotonic()))
            if self.polling:
                raise ApiError(409, "Conflict: another getUpdates request is active")
            if allowed is not None:
                s["allowed_updates"] = allowed
            if offset < 0:
                s["updates"] = s["updates"][offset:]
            else:
                s["updates"] = [u for u in s["updates"] if u["update_id"] >= offset]
            self._save()
            self.polling = True
            self.poll_cancelled = cancelled
            try:
                end = time.monotonic() + timeout
                while not s["updates"] and not self.closed and time.monotonic() < end:
                    if cancelled and cancelled():
                        return []
                    self.changed.wait(min(.05, max(0, end - time.monotonic())))
                return s["updates"][:limit]
            finally:
                self.polling = False
                self.poll_cancelled = None
                self.changed.notify_all()
        if method == "getWebhookInfo":
            from .webhook import webhook_info
            return webhook_info(self)
        if method in ("setWebhook", "deleteWebhook"):
            from .webhook import webhook_method
            return webhook_method(self, method, p)
        if method in ("getMyName", "getMyDescription", "getMyShortDescription", "setMyName", "setMyDescription",
                      "setMyShortDescription", "getMyCommands", "setMyCommands", "deleteMyCommands"):
            from .profile import profile_bot
            return profile_bot(self, method, p)
        raise ApiError(404, "Not Found: method not implemented")

    @staticmethod
    def parse_markup(value):
        if isinstance(value, str):
            value = load_wire_json(value)
        if not isinstance(value, dict):
            bad("invalid or unsupported reply_markup")
        if value == {"remove_keyboard": True}:
            return None, None, True
        inline = "inline_keyboard" in value
        key = "inline_keyboard" if inline else "keyboard"
        allowed = {key} if inline else {key, "one_time_keyboard", "resize_keyboard"}
        rows = value.get(key)
        if set(value) - allowed or not isinstance(rows, list) or not 1 <= len(rows) <= 100:
            bad("invalid or unsupported reply_markup")
        result, count = [], 0
        for row in rows:
            if not isinstance(row, list) or not 1 <= len(row) <= 8:
                bad("invalid or unsupported reply_markup")
            out = []
            for cell in row:
                if not inline and isinstance(cell, str):
                    cell = {"text": cell}
                if not isinstance(cell, dict) or set(cell) != ({"text", "callback_data"} if inline else {"text"}):
                    bad("invalid or unsupported reply_markup")
                text = cell["text"]
                if not isinstance(text, str) or not text.strip() or len(text) > 256:
                    bad("invalid or unsupported reply_markup")
                if inline and (not isinstance(cell["callback_data"], str) or not 1 <= len(cell["callback_data"].encode()) <= 64):
                    bad("invalid or unsupported reply_markup")
                out.append(clone(cell) if inline else text)
                count += 1
            result.append(out)
        if count > 100:
            bad("invalid or unsupported reply_markup")
        if inline:
            return {key: result}, None, False
        return None, {"keyboard": result, "one_time_keyboard": bool(value.get("one_time_keyboard", False)),
                      "resize_keyboard": bool(value.get("resize_keyboard", False)), "hidden": False}, False
