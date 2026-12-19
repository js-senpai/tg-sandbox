# TG Sandbox for Python

A local Telegram Bot API testing environment for Python. The engine starts inside your Python process and listens on IPv4 loopback. No executable path, Go toolchain or Telegram credentials are required.

## Installation

```sh
python -m pip install tg-sandbox
```

## Requirements

Python 3.10 or newer with the standard library's `sqlite3` module. The base package has no third-party runtime dependencies. The optional aiogram adapter requires aiogram 3.

## Quick start

```python
from tg_sandbox import Sandbox

with Sandbox.start() as sandbox:
    sandbox.send_message("/start")
    update = sandbox.bot_api("getUpdates")[0]
    sandbox.bot_api("sendMessage", chat_id=update["message"]["chat"]["id"], text="Hello")
    assert [m["text"] for m in sandbox.messages()] == ["/start", "Hello"]
```

The context manager stops the engine. Open `sandbox.studio_url` for the local Studio. Configure python-telegram-bot using `ApplicationBuilder().token(sandbox.token)` and the keyword arguments returned by `sandbox.adapters.ptb()`. For aiogram, pass `sandbox.adapters.aiogram()` as the Bot session. The SDK methods are synchronous. Async applications can use `asyncio.to_thread` for blocking calls.

## Persistence and connections

```python
with Sandbox.start(database_path="sandbox.sqlite") as sandbox:
    sandbox.send_message("Saved")
```

The new SQLite format is specific to the Python engine and cannot open databases created by the former Go runtime. Persistence restores virtual state and each bot's token, so existing bot tokens remain valid across database-backed restarts. Databases created by a version that did not store tokens receive fresh tokens on first open, then retain them on subsequent restarts. The session control key remains process-local; use the current `sandbox.config` to attach another client. Omit `database_path` for an isolated in-memory session. Closing an attached client leaves the engine running. Treat the configuration as private because it contains the control key.

## Testing features

The SDK supports virtual users, groups, channels, message editing, keyboards and callbacks, local media, polling, explicitly authorized loopback webhooks, Business fixtures, Mini Apps and CloudStorage, synthetic Stars payments, scenarios, snapshots and fault injection. Only the implemented Bot API subset is available. Network destinations must be explicitly authorized. No request is forwarded to production Telegram.

Failed API calls raise `RuntimeError` with `status`, Bot API `error_code` and wire `description` attributes. For a valid 429 retry delay, use `retry_after`.

Python SDK calls are synchronous. In async applications, use `asyncio.to_thread` when needed. When porting Node examples, media-group items use `data` here (`bytes` in Node), and `mini_app_storage` takes the operation string separately from its keyword fields. See the [SDK interface comparison](../../docs/COMPATIBILITY.md).

## Development

From the repository root, install the source package with `python -m pip install -e sdk/python`, or set `PYTHONPATH=sdk/python` for local imports.

```sh
PYTHONPATH=sdk/python python -m unittest discover -s sdk/python/tests -v
```

