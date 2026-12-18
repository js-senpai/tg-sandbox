"""Private SQLite state files and optimistic revision checks."""
import os
import json
import sqlite3
import stat
from pathlib import Path


def _private_file(path):
    try:
        info = os.lstat(path)
    except FileNotFoundError:
        return None
    if not stat.S_ISREG(info.st_mode) or os.name != "nt" and info.st_mode & 0o077:
        raise ValueError("Database and sidecars must be private regular files")
    return info


def _check_existing(filename, fd, size):
    if not size:
        return
    header = os.read(fd, 100)
    # The engine uses rollback journals. Do not change another database's
    # journal mode or open a WAL database in a mode that creates sidecars.
    if len(header) < 100 or header[:16] != b"SQLite format 3\x00" or header[18:20] != b"\x01\x01":
        raise ValueError("Unsupported sandbox database format")
    uri = Path(filename).as_uri() + "?mode=ro"
    db = sqlite3.connect(uri, uri=True)
    try:
        columns = [r[1] for r in db.execute("PRAGMA table_info(sandbox_state)")]
        if columns != ["id", "version", "revision", "payload"]:
            raise ValueError("Unsupported sandbox database schema")
        row = db.execute("SELECT payload FROM sandbox_state WHERE id=1 AND length(CAST(payload AS BLOB))<=67108864").fetchone()
        if row is None:
            raise ValueError("Invalid sandbox database state")
        value = json.loads(row[0])
        if not isinstance(value, dict) or "bot" not in value or "accounts" not in value:
            raise ValueError("Invalid Python sandbox database state")
    finally:
        db.close()


def open_database(path):
    if not os.fspath(path):
        raise ValueError("Invalid database path")
    filename = os.path.abspath(path)
    for suffix in ("-journal", "-wal", "-shm"):
        _private_file(filename + suffix)
    before = _private_file(filename)
    flags = os.O_RDWR | getattr(os, "O_NOFOLLOW", 0)
    if before is None:
        flags |= os.O_CREAT | os.O_EXCL
    fd = os.open(filename, flags, 0o600)
    try:
        opened = os.fstat(fd)
        after = _private_file(filename)
        if (after is None or not os.path.samestat(opened, after)
                or before is not None and not os.path.samestat(before, opened)):
            raise ValueError("Database changed during open")
        _check_existing(filename, fd, opened.st_size)
        db = sqlite3.connect(filename, check_same_thread=False)
        try:
            current = _private_file(filename)
            if current is None or not os.path.samestat(opened, current):
                raise ValueError("Database changed during open")
            db.execute("PRAGMA journal_mode=DELETE")
            db.execute("CREATE TABLE IF NOT EXISTS sandbox_state (id INTEGER PRIMARY KEY CHECK(id=1), version INTEGER NOT NULL, revision INTEGER NOT NULL, payload TEXT NOT NULL)")
            row = db.execute("SELECT version, revision, payload FROM sandbox_state WHERE id=1 AND length(CAST(payload AS BLOB))<=67108864").fetchone()
            if row and (row[0] != 1 or row[1] < 0):
                raise ValueError("Unsupported sandbox database version")
            if not row and db.execute("SELECT 1 FROM sandbox_state WHERE id=1").fetchone():
                raise ValueError("Sandbox database exceeds size limit")
            return db, row
        except BaseException:
            db.close()
            raise
    finally:
        os.close(fd)
