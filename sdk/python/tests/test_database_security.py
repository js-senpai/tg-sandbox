"""Database file boundaries and optimistic writer protection."""
import os
import hashlib
import sqlite3
import tempfile
import unittest
from pathlib import Path

from tg_sandbox import Sandbox
from tg_sandbox.database import open_database


class DatabaseSecurityTests(unittest.TestCase):
    def open_database_for_test(self, path):
        connection, row = open_database(path)
        connection.close()
        return row

    def test_rejects_foreign_database_without_modifying_it(self):
        with tempfile.TemporaryDirectory() as directory:
            db = Path(directory) / "go.sqlite"
            with sqlite3.connect(db) as conn:
                conn.execute("PRAGMA journal_mode=WAL")
                conn.execute("CREATE TABLE sandbox_state (id INTEGER PRIMARY KEY, schema_version INTEGER NOT NULL, revision INTEGER NOT NULL, payload BLOB NOT NULL)")
                conn.execute("INSERT INTO sandbox_state VALUES (1, 1, 0, ?)", (b'{"bot_id":123456}',))
            conn.close()
            db.chmod(0o600)
            before = hashlib.sha256(db.read_bytes()).digest()
            with self.assertRaises((ValueError, sqlite3.Error)):
                self.open_database_for_test(db)
            self.assertEqual(hashlib.sha256(db.read_bytes()).digest(), before)

    def test_private_regular_files_and_sidecars(self):
        with tempfile.TemporaryDirectory() as directory:
            db = Path(directory) / "state.sqlite"
            self.assertIsNone(self.open_database_for_test(db))
            if os.name != "nt":
                self.assertEqual(db.stat().st_mode & 0o077, 0)
                db.chmod(0o644)
                with self.assertRaises(ValueError):
                    self.open_database_for_test(db)
                self.assertEqual(db.stat().st_mode & 0o777, 0o644)
                db.chmod(0o600)
            link = Path(directory) / "link.sqlite"
            try:
                link.symlink_to(db)
            except OSError:
                self.skipTest("Symlinks unavailable")
            with self.assertRaises(ValueError):
                self.open_database_for_test(link)
            for suffix in ("-journal", "-wal", "-shm"):
                sidecar = Path(str(db) + suffix)
                sidecar.mkdir()
                try:
                    with self.assertRaises(ValueError):
                        self.open_database_for_test(db)
                finally:
                    sidecar.rmdir()
            sidecar = Path(str(db) + "-journal")
            target = Path(directory) / "unrelated"
            target.write_bytes(b"unchanged")
            sidecar.symlink_to(target)
            with self.assertRaises(ValueError):
                self.open_database_for_test(db)
            self.assertEqual(target.read_bytes(), b"unchanged")

    def test_stale_writer_cannot_overwrite(self):
        with tempfile.TemporaryDirectory() as directory:
            db = Path(directory) / "state.sqlite"
            with Sandbox.start(database_path=db, timeout=60) as first, Sandbox.start(database_path=db, timeout=60) as second:
                first.send_message("committed")
                with self.assertRaisesRegex(RuntimeError, "HTTP 503"):
                    second.send_message("stale")
                self.assertEqual(second.messages(), [])
            with Sandbox.start(database_path=db, timeout=60) as reopened:
                self.assertEqual([m["text"] for m in reopened.messages()], ["committed"])
