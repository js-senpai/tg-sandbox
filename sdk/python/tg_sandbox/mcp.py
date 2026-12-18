"""Local stdio MCP adapter for the versioned sandbox control API."""
import json
import os
import re
import sys
import urllib.error
import urllib.request
from pathlib import Path

TOOLS = json.loads(Path(__file__).with_name("mcp-tools.json").read_text(encoding="utf-8"))
READ_ONLY = {"health", "bots_list", "messages_list", "scenario_validate", "snapshot_list", "fault_list"}
SCOPED = {"messages_list", "message_send", "scenario_validate", "scenario_run", "fault_list", "fault_set", "fault_clear"}
MAX_REQUEST = 65536
MAX_RESPONSE = 256 << 10


def object_pairs(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("duplicate key")
        result[key] = value
    return result


def parse(data):
    def invalid(_):
        raise ValueError("invalid number")
    value = json.loads(data, object_pairs_hook=object_pairs, parse_constant=invalid)
    def depth(item, level):
        if level > 32:
            raise ValueError("too deeply nested")
        if isinstance(item, dict):
            for child in item.values():
                depth(child, level + 1)
        elif isinstance(item, list):
            for child in item:
                depth(child, level + 1)
    depth(value, 0)
    return value


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


class Client:
    def __init__(self, root, key, read_only=False):
        match = re.fullmatch(r"http://127\.0\.0\.1:([1-9][0-9]{0,4})", root)
        if not match or int(match[1]) > 65535 or not re.fullmatch(r"[!-~]{1,256}", key):
            raise ValueError("invalid local configuration")
        self.root, self.key, self.read_only = root, key, read_only
        self.http = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())

    def request(self, path, body=None):
        data = None if body is None else json.dumps(body, ensure_ascii=False, allow_nan=False).encode()
        if data is not None and len(data) > MAX_REQUEST:
            raise ValueError("scenario or arguments too large")
        headers = {} if path == "/health" else {"Authorization": "Bearer " + self.key}
        if data is not None:
            headers["Content-Type"] = "application/json"
        try:
            with self.http.open(urllib.request.Request(self.root + path, data, headers), timeout=20) as response:
                raw = response.read(MAX_RESPONSE + 1)
                if len(raw) > MAX_RESPONSE:
                    raise ValueError("sandbox response unavailable or too large")
        except urllib.error.HTTPError as error:
            raise ValueError(f"sandbox request failed (HTTP {error.code})") from None
        except (OSError, urllib.error.URLError):
            raise ValueError("local sandbox transport failed") from None
        try:
            envelope = parse(raw)
            if envelope.get("ok") is not True or "result" not in envelope:
                raise ValueError()
            return envelope["result"]
        except (ValueError, AttributeError):
            raise ValueError("invalid sandbox response") from None

    def tools(self):
        return [tool for tool in TOOLS if not self.read_only or tool["name"] in READ_ONLY]

    def invoke(self, name, args):
        if not isinstance(args, dict):
            raise ValueError("invalid tool arguments")
        args = dict(args)
        base = "/sandbox/v1/"
        def invalid():
            raise ValueError("invalid tool arguments")
        def fields(allowed, required=()):
            if set(args) - set(allowed) or set(required) - set(args):
                invalid()
        def integer(value, low=1):
            return type(value) is int and low <= value <= 9007199254740991
        if "bot_id" in args:
            bot_id = args.pop("bot_id")
            if name not in SCOPED or not integer(bot_id):
                invalid()
            base += f"bots/{bot_id}/"
        if name == "health":
            fields([])
            return self.request("/health")
        if name == "bots_list":
            fields([])
            result = self.request(base + "bots")
            if not isinstance(result, list):
                raise ValueError("invalid bot profile response")
            return [{k: v for k, v in bot.items() if k in ("id", "is_bot", "first_name", "username")} for bot in result]
        if name == "bot_create":
            fields(["first_name", "username"], ["first_name", "username"])
            result = self.request(base + "bots", args)["bot"]
            return {k: v for k, v in result.items() if k in ("id", "is_bot", "first_name", "username")}
        if name in ("snapshot_list", "fault_list", "fault_clear"):
            fields([])
            path = "snapshots" if name == "snapshot_list" else "faults"
            return self.request(base + path, {"clear": True} if name == "fault_clear" else None)
        if name == "messages_list":
            fields(["chat_id"])
            query = ""
            if "chat_id" in args:
                value = args["chat_id"]
                if not integer(value, -9007199254740991) or value == 0:
                    invalid()
                query = "?chat_id=" + str(value)
            return self.request(base + "messages" + query)
        if name == "message_send":
            fields(["user_id", "text"], ["user_id", "text"])
            if not integer(args["user_id"]) or not isinstance(args["text"], str) or not args["text"]:
                invalid()
            return self.request(base + "messages", args)
        if name in ("scenario_validate", "scenario_run"):
            fields(["version", "steps"], ["version", "steps"])
            return self.request(base + "scenarios/" + name.split("_")[1], args)
        if name in ("snapshot_create", "snapshot_restore", "snapshot_delete"):
            fields(["name"], ["name"])
            if not isinstance(args["name"], str) or not args["name"]:
                invalid()
            return self.request(base + "snapshots", dict(args, action=name.split("_")[1]))
        if name == "fault_set":
            fields(["method", "kind", "count", "status", "delay_ms", "retry_after"])
            return self.request(base + "faults", args)
        raise ValueError("unknown tool")


def serve(client, source, target):
    initialized = ready = False
    known = {tool["name"] for tool in client.tools()}
    def error(id_, code, message):
        return {"jsonrpc": "2.0", "id": id_, "error": {"code": code, "message": message}}
    def result(id_, value):
        return {"jsonrpc": "2.0", "id": id_, "result": value}
    def valid_params(params, allowed):
        return isinstance(params, dict) and not (set(params) - set(allowed) - {"_meta"}) and (
            "_meta" not in params or isinstance(params["_meta"], dict))
    while True:
        line = source.readline((128 << 10) + 1)
        if not line:
            break
        if len(line) > 128 << 10:
            raise ValueError("frame too large")
        try:
            frame = parse(line)
        except (ValueError, RecursionError, UnicodeError):
            response = error(None, -32700, "Parse error")
        else:
            if not isinstance(frame, dict) or set(frame) - {"jsonrpc", "id", "method", "params"} or frame.get("jsonrpc") != "2.0" or not isinstance(frame.get("method"), str) or not frame["method"] or ("id" in frame and type(frame["id"]) not in (str, int, float)):
                response = error(None, -32600, "Invalid Request")
            else:
                method, params = frame["method"], frame.get("params", {})
                if "id" not in frame:
                    if method == "notifications/initialized" and initialized and valid_params(params, []):
                        ready = True
                    continue
                id_ = frame["id"]
                if method == "initialize":
                    info = params.get("clientInfo") if isinstance(params, dict) else None
                    valid = valid_params(params, ["protocolVersion", "capabilities", "clientInfo"]) and isinstance(params.get("protocolVersion"), str) and bool(params["protocolVersion"]) and isinstance(params.get("capabilities"), dict) and isinstance(info, dict) and all(isinstance(info.get(k), str) and info[k] for k in ("name", "version"))
                    if initialized or not valid:
                        response = error(id_, -32602, "Invalid initialization")
                    else:
                        initialized = True
                        response = result(id_, {"protocolVersion": "2025-06-18", "capabilities": {"tools": {}}, "serverInfo": {"name": "tg-sandbox", "version": "0.0.0-alpha.0"}})
                elif method == "ping":
                    response = result(id_, {}) if valid_params(params, []) else error(id_, -32602, "Invalid params")
                elif not ready:
                    response = error(id_, -32002, "Server not initialized")
                elif method == "tools/list":
                    response = result(id_, {"tools": client.tools()}) if valid_params(params, []) else error(id_, -32602, "Invalid params")
                elif method == "tools/call":
                    if not valid_params(params, ["name", "arguments"]) or not isinstance(params.get("name"), str) or params["name"] not in known:
                        response = error(id_, -32602, "Invalid tool name")
                    else:
                        try:
                            value = json.dumps(client.invoke(params["name"], params.get("arguments", {})), ensure_ascii=False, separators=(",", ":"))
                            failed = False
                        except (ValueError, KeyError, TypeError) as exc:
                            value, failed = str(exc) if isinstance(exc, ValueError) else "invalid tool arguments", True
                        response = result(id_, {"content": [{"type": "text", "text": value}], "isError": failed})
                else:
                    response = error(id_, -32601, "Method not found")
        target.write(json.dumps(response, ensure_ascii=True, allow_nan=False) + "\n")
        target.flush()


def main():
    try:
        mode = os.environ.get("TG_SANDBOX_MCP_READ_ONLY", "")
        if mode not in ("", "0", "1"):
            raise ValueError()
        client = Client(os.environ.get("TG_SANDBOX_API_ROOT", ""), os.environ.get("TG_SANDBOX_CONTROL_KEY", ""), mode == "1")
        serve(client, sys.stdin, sys.stdout)
    except (ValueError, OSError):
        print("TG Sandbox MCP: invalid configuration or transport failure", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
