"""Exercise a clean installation of the Python wheel."""
from pathlib import Path

from tg_sandbox import Sandbox


database = Path.cwd() / "installed-python.sqlite"
with Sandbox.start(database_path=database, timeout=60) as sandbox:
    assert sandbox.bot_api("getMe")["is_bot"]
    sandbox.send_message("/start")

with Sandbox.start(database_path=database, timeout=60) as sandbox:
    assert sandbox.messages()[0]["text"] == "/start"
