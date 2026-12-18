"""Exercise a clean installation of the Python wheel."""
from importlib.metadata import metadata
from pathlib import Path

from tg_sandbox import Sandbox


package_metadata = metadata("tg-sandbox")
assert package_metadata["Description-Content-Type"] == "text/markdown"
description = package_metadata.get_payload()
assert "# TG Sandbox for Python" in description
assert "## Quick start" in description

database = Path.cwd() / "installed-python.sqlite"
with Sandbox.start(database_path=database, timeout=60) as sandbox:
    assert sandbox.bot_api("getMe")["is_bot"]
    sandbox.send_message("/start")

with Sandbox.start(database_path=database, timeout=60) as sandbox:
    assert sandbox.messages()[0]["text"] == "/start"
