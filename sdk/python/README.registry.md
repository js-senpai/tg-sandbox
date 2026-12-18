# TG Sandbox — Local Telegram Bot API Emulator

[Documentation](https://tg-sandbox.pages.dev/docs/) · [Website](https://tg-sandbox.pages.dev/) · [GitHub](https://github.com/js-senpai/tg-sandbox)

**Version @PY_VERSION@.** @RELEASE_NOTE@

TG Sandbox runs a local Telegram Bot API testing engine in Python. It requires Python 3.10+ with the standard library `sqlite3` module. The base package has no third-party runtime dependencies and needs no executable path.

## Installation

```sh
python -m pip install tg-sandbox==@PY_VERSION@
```

For the optional aiogram adapter, install `tg-sandbox[aiogram]==@PY_VERSION@`.

For source development

```sh
git clone --branch @SOURCE_TAG@ https://github.com/js-senpai/tg-sandbox.git
cd tg-sandbox
python -m pip install -e sdk/python
```

## Quick start

```python
from tg_sandbox import Sandbox

with Sandbox.start() as sandbox:
    sandbox.send_message("/start")
    update = sandbox.bot_api("getUpdates")[0]
    sandbox.bot_api("sendMessage", chat_id=update["message"]["chat"]["id"], text="Hello")
    assert [m["text"] for m in sandbox.messages()] == ["/start", "Hello"]
```

The context manager stops the engine. Open `sandbox.studio_url` for the local Studio. Use `database_path` to persist state in the Python engine's SQLite format. Databases from the former Go runtime are incompatible.

## Features

Virtual users, groups and channels, message lifecycle, keyboards, callbacks, local media, polling, explicitly authorized loopback webhooks, Business fixtures, Mini Apps, CloudStorage, synthetic Stars payments, scenarios, snapshots and fault injection are supported within the implemented Bot API subset.

The SDK supports local framework configuration through `sandbox.adapters.ptb()` and `sandbox.adapters.aiogram()`. Keep connection configurations private because they contain the control key.

## License

Apache-2.0. See the repository license and notices.
