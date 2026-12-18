"""Compare synthetic HTTP sequences with the Go reference. No credentials are printed."""
import argparse
import json
import re
import subprocess
import sys
import urllib.error
import urllib.request
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tests" / "contract"))
from test_http import startup


def normalize(value):
    if isinstance(value, list):
        return [normalize(item) for item in value]
    if isinstance(value, dict):
        return {key: normalize(item) for key, item in value.items()
                if key not in {"date", "edit_date", "last_incoming", "unix_time"}}
    return value


def differences(left, right, path="$"):
    if type(left) is not type(right):
        return [path + " (type)"]
    if isinstance(left, dict):
        result = [path + "." + key + " (missing)" for key in sorted(left.keys() - right.keys())]
        result += [path + "." + key + " (extra)" for key in sorted(right.keys() - left.keys())]
        for key in sorted(left.keys() & right.keys()):
            result += differences(left[key], right[key], path + "." + key)
        return result
    if isinstance(left, list):
        if len(left) != len(right):
            return [path + " (length)"]
        return [item for i, (a, b) in enumerate(zip(left, right))
                for item in differences(a, b, f"{path}[{i}]")]
    return [] if left == right else [path + " (value)"]


class Session:
    def __init__(self, command):
        self.process, self.config = startup(command)
        self.http = urllib.request.build_opener(urllib.request.ProxyHandler({}))

    def close(self):
        self.process.terminate()
        try:
            self.process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            self.process.kill()
            self.process.wait()
        self.process.stdout.close()

    def call(self, method, data, control=False):
        path = "/sandbox/v1/" + method if control else "/bot" + self.config["bot_token"] + "/" + method
        headers = {"Content-Type": "application/json"}
        if control:
            headers["Authorization"] = "Bearer " + self.config["control_key"]
        body = None if data is None else json.dumps(data, ensure_ascii=False).encode()
        request = urllib.request.Request(self.config["api_root"] + path, body, headers)
        try:
            response = self.http.open(request, timeout=5)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            result = normalize(json.load(response))
            # Snapshot byte counts describe each engine's own serialization.
            if control and method == "snapshots" and isinstance(result.get("result"), dict):
                size = result["result"].get("bytes")
                if type(size) is int and size > 0:
                    result["result"]["bytes"] = "<serialized size>"
            return response.status, result


def compare_method_inventory(reference_command, engine_command):
    source = (Path(__file__).resolve().parents[1] / "internal/runtime/faults.go").read_text()
    section = source.split("func faultMethod", 1)[1].split("func(s *server)controlFaults", 1)[0]
    methods = re.findall(r'"([A-Za-z]+)"', section)
    if not methods or len(methods) != len(set(methods)):
        raise ValueError("Invalid Go method inventory")
    reference, engine = Session(reference_command), None
    try:
        engine = Session(engine_command)
        count = 0
        for method in methods:
            left, right = reference.call(method, {}, False), engine.call(method, {}, False)
            diff = differences(left[1], right[1]) if left[0] == right[0] else ["HTTP status"]
            if diff:
                count += 1
                print(method, ", ".join(diff[:20]))
        print(f"{len(methods) - count}/{len(methods)} matching method validation responses")
        return count
    finally:
        if engine:
            engine.close()
        reference.close()


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--reference", required=True, help="JSON argument array")
    parser.add_argument("--engine", required=True, help="JSON argument array")
    args = parser.parse_args()
    reference_command, engine_command = json.loads(args.reference), json.loads(args.engine)
    reference = Session(reference_command)
    try:
        engine = Session(engine_command)
        try:
            steps = [
                ("getMe", {}, False),
                ("messages", {"text": "/start"}, True),
                ("getUpdates", {"timeout": 0}, False),
                ("sendMessage", {"chat_id": 100001, "text": "Hello"}, False),
                ("messages", None, True),
                ("sendMessage", {"chat_id": 999999, "text": "invalid"}, False),
                ("users", {"first_name": "Alice"}, True),
                ("sendMessage", {"chat_id": 100002, "text": "early"}, False),
                ("messages", {"user_id": 100002, "text": "Hello"}, True),
                ("groups", {"title": "Group", "type": "supergroup", "owner_id": 100001}, True),
                ("getChat", {"chat_id": -1000123456001}, False),
                ("business/eligibility", {"enabled": True}, True),
                ("business/accounts", {"user_id": 100001, "enabled": True}, True),
                ("business/connections", {"user_id": 100001, "is_enabled": True, "rights": {"can_reply": True}}, True),
                ("business/chats", {"business_connection_id": "sandbox-business-123456-100001", "chat_id": 100002, "enabled": True}, True),
                ("business/messages", {"business_connection_id": "sandbox-business-123456-100001", "chat_id": 100002, "text": "Hi"}, True),
                ("sendMessage", {"business_connection_id": "sandbox-business-123456-100001", "chat_id": 100002, "text": "Reply"}, False),
                ("getUpdates", {"timeout": 0}, False),
            ]
            group = -1000123456001
            group_path = f"groups/{group}"
            steps.extend([
                (group_path + "/members", {"user_id": 100002, "status": "member"}, True),
                (group_path + "/members", {"user_id": 123456, "status": "administrator",
                                           "rights": {"can_change_info": True, "can_restrict_members": True}}, True),
                ("getChatMember", {"chat_id": group, "user_id": 123456}, False),
                ("getChatAdministrators", {"chat_id": group}, False),
                ("getChatMemberCount", {"chat_id": group}, False),
                (group_path + "/messages", {"user_id": 100002, "text": "/start"}, True),
                ("sendMessage", {"chat_id": group, "text": "Group reply"}, False),
                ("setChatTitle", {"chat_id": group, "title": "Updated group"}, False),
                ("getChat", {"chat_id": group}, False),
                ("banChatMember", {"chat_id": group, "user_id": 100002}, False),
                ("getChatMember", {"chat_id": group, "user_id": 100002}, False),
                ("unbanChatMember", {"chat_id": group, "user_id": 100002}, False),
                ("getUpdates", {"timeout": 0}, False),
                ("scenarios/validate", {"version": 1, "steps": [{"op": "send_message", "user_id": 100001, "text": "scenario"}]}, True),
                ("scenarios/run", {"version": 1, "steps": [{"op": "send_message", "user_id": 100001, "text": "scenario"}]}, True),
                ("snapshots", {"action": "create", "name": "baseline"}, True),
                ("messages", {"text": "temporary"}, True),
                ("snapshots", {"action": "restore", "name": "baseline"}, True),
                ("messages", None, True),
                ("snapshots", {"action": "delete", "name": "baseline"}, True),
                ("faults", {"method": "sendMessage", "kind": "rate_limit", "count": 1, "retry_after": 2}, True),
                ("sendMessage", {"chat_id": 100001, "text": "retry"}, False),
                ("sendMessage", {"chat_id": 100001, "text": "retry"}, False),
                ("payments/balance", {"user_id": 100001, "balance": 100}, True),
                ("sendInvoice", {"chat_id": 100001, "title": "Product", "description": "Local",
                                 "payload": "order", "currency": "XTR", "provider_token": "",
                                 "prices": [{"label": "Product", "amount": 25}]}, False),
                ("getMyStarBalance", {}, False),
                ("mini-app/allow", {"url": "http://127.0.0.1:3000/app"}, True),
                ("mini-app/storage", {"user_id": 100001, "url": "http://127.0.0.1:3000/app",
                                      "operation": "set", "key": "key", "value": "value"}, True),
                ("mini-app/storage", {"user_id": 100001, "url": "http://127.0.0.1:3000/app",
                                      "operation": "get", "keys": ["key", "missing"]}, True),
                ("webhook/allow", {"url": "http://127.0.0.1:3000/hook"}, True),
                ("getWebhookInfo", {}, False),
            ])
            count = 0
            for name, data, control in steps:
                left = reference.call(name, data, control)
                right = engine.call(name, data, control)
                diff = differences(left[1], right[1]) if left[0] == right[0] else ["HTTP status"]
                if diff:
                    count += 1
                    print(name, ", ".join(diff[:20]))
            print(f"{len(steps) - count}/{len(steps)} matching responses")
        finally:
            engine.close()
    finally:
        reference.close()
    return bool(count + compare_method_inventory(reference_command, engine_command))


if __name__ == "__main__":
    sys.exit(main())
