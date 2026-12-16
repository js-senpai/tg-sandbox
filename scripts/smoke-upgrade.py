"""Linux process-level migration and backup-based rollback, with two real builds."""
import contextlib
import hashlib
import json
import pathlib
import re
import select
import shutil
import sqlite3
import subprocess
import sys
import tempfile
import urllib.error
import urllib.request

CONTROL = "/sandbox/v1"
OLD = "1dbfc10c2162b9272620bb4252ee38ca88415734"
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


class Runtime:
    def __init__(self, startup):
        self.root = startup["api_root"]
        self.token = startup["bot_token"]
        self.key = startup["control_key"]
        assert startup["protocol_version"] == 1
        assert re.fullmatch(r"http://127\.0\.0\.1:[0-9]+", self.root)

    def call(self, path, body=None, *, key=None, status=200):
        headers = {"Content-Type": "application/json"}
        if key is not None:
            headers["Authorization"] = "Bearer " + key
        request = urllib.request.Request(self.root + path,
            data=None if body is None else json.dumps(body).encode(), headers=headers)
        try:
            with OPENER.open(request, timeout=10) as response:
                code, result = response.status, json.load(response)
        except urllib.error.HTTPError as response:
            with response:
                code, result = response.code, json.load(response)
        assert code == status, f"Unexpected HTTP status {code}; wanted {status}"
        assert result["ok"] is (status == 200)
        return result.get("result")

    def control(self, path, body=None):
        return self.call(CONTROL + path, body, key=self.key)

    def bot(self, method, body=None, *, token=None, status=200):
        return self.call("/bot" + (token or self.token) + "/" + method,
                         {} if body is None else body, status=status)


@contextlib.contextmanager
def start(binary, db):
    with subprocess.Popen([str(binary), "-port", "0", "-json", "-db", str(db)],
                          stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
                          text=True) as proc:
        try:
            ready, _, _ = select.select([proc.stdout], [], [], 20)
            assert ready, "Runtime startup timed out"
            line = proc.stdout.readline()
            assert line, "Runtime exited before startup"
            session = Runtime(json.loads(line))
            assert session.call("/health")["status"] == "ready"
            yield session
        finally:
            if proc.poll() is None:
                proc.terminate()
                try:
                    proc.wait(timeout=10)
                except subprocess.TimeoutExpired:
                    proc.kill()
                    proc.wait()
                    raise AssertionError("Runtime did not stop gracefully")
            assert proc.returncode == 0, "Runtime did not exit cleanly"


def inspect(db):
    with contextlib.closing(sqlite3.connect(db.as_uri() + "?mode=ro", uri=True)) as conn:
        assert conn.execute("PRAGMA integrity_check").fetchall() == [("ok",)]
        return conn.execute("SELECT schema_version FROM sandbox_state WHERE id=1").fetchone()[0]


def closed_copy(src, dst):
    assert all(not pathlib.Path(str(src) + suffix).exists()
               for suffix in ("-wal", "-shm", "-journal")), "Database has sidecars"
    shutil.copy2(src, dst)
    assert digest(src) == digest(dst)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def history(session, path="/messages"):
    return [message["text"] for message in session.control(path)]


def main(old, new):
    with tempfile.TemporaryDirectory(prefix="tg-upgrade-") as tmp:
        root = pathlib.Path(tmp)
        live, backup, probe, rollback = (root / name for name in
            ("live.sqlite", "before.sqlite", "probe.sqlite", "rollback.sqlite"))
        with start(old, live) as s:
            user = s.control("/users", {"first_name": "Upgrade fixture", "is_premium": True})["user"]["id"]
            child = s.control("/bots", {"first_name": "Secondary", "username": "upgrade_fixture_bot"})
            scope = "/bots/" + str(child["bot"]["id"])
            s.control("/messages", {"user_id": user, "text": "acknowledged"})
            first = s.bot("getUpdates")[0]["update_id"]
            assert s.bot("getUpdates", {"offset": first + 1}) == []
            s.control("/messages", {"user_id": user, "text": "pending"})
            s.control(scope + "/messages", {"text": "secondary pending"})
            old_token, old_key, old_child = s.token, s.key, child["bot_token"]
        assert inspect(live) == 1
        closed_copy(live, backup)
        before_hash = digest(backup)
        print("Historical v1 runtime generated real multi-bot database", flush=True)

        with start(new, live) as s:
            assert s.token != old_token and s.key != old_key
            s.bot("getMe", token=old_token, status=401)
            s.call(CONTROL + "/messages", key=old_key, status=401)
            assert history(s) == ["acknowledged", "pending"]
            child_token = s.control(scope)["bot_token"]
            assert child_token != old_child
            s.bot("getMe", token=old_child, status=401)
            assert history(s, scope + "/messages") == ["secondary pending"]
            assert [u["message"]["text"] for u in s.bot("getUpdates")] == ["pending"]
            assert [u["message"]["text"] for u in s.bot("getUpdates", token=child_token)] == ["secondary pending"]
            s.bot("sendMessage", {"chat_id": user, "text": "after upgrade"})
        assert inspect(live) == 2
        with start(new, live) as s:
            assert history(s) == ["acknowledged", "pending", "after upgrade"]
            assert history(s, scope + "/messages") == ["secondary pending"]
        print("Migration v1 -> v2, isolated histories, offsets, token rotation and restart passed", flush=True)

        closed_copy(live, probe)
        probe_hash = digest(probe)
        result = subprocess.run([str(old), "-port", "0", "-json", "-db", str(probe)],
                                capture_output=True, timeout=15)
        assert result.returncode != 0 and not result.stdout
        assert b"unsupported sandbox database schema" in result.stderr
        assert digest(probe) == probe_hash and inspect(probe) == 2
        print("Legacy runtime rejects migrated database without changing the disposable probe", flush=True)

        assert digest(backup) == before_hash
        closed_copy(backup, rollback)
        with start(old, rollback) as s:
            assert history(s) == ["acknowledged", "pending"]
            assert history(s, scope + "/messages") == ["secondary pending"]
            assert [u["message"]["text"] for u in s.bot("getUpdates")] == ["pending"]
            child_token = s.control(scope)["bot_token"]
            assert [u["message"]["text"] for u in s.bot("getUpdates", token=child_token)] == ["secondary pending"]
            s.bot("sendMessage", {"chat_id": user, "text": "after rollback"})
        assert inspect(rollback) == 1
        assert digest(backup) == before_hash and inspect(live) == 2
        with start(new, live) as s:
            assert history(s) == ["acknowledged", "pending", "after upgrade"]
        print("Backup-based rollback passed; upgraded data kept separately", flush=True)


if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit("usage: smoke-upgrade.py OLD_BINARY NEW_BINARY")
    main(*(pathlib.Path(arg).resolve(strict=True) for arg in sys.argv[1:]))
