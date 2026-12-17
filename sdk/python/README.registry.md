# TG Sandbox — Local Telegram Bot API Emulator

**Test the bot. Not your Telegram account.**

[Documentation](https://tg-sandbox.pages.dev/docs/) · [Website](https://tg-sandbox.pages.dev/) · [GitHub](https://github.com/js-senpai/tg-sandbox) · [Compatibility](https://tg-sandbox.pages.dev/compatibility/) · [Issues](https://github.com/js-senpai/tg-sandbox/issues)

TG Sandbox is an open-source, local-first Telegram Bot API emulator and testing toolkit for Python developers. Test virtual users, chats, commands, callbacks and failure scenarios without real Telegram accounts or production bot credentials. Python and Node.js SDKs share a local Go runtime, with a browser Studio and bounded automation tools for CI and AI coding agents.

> **Version @PY_VERSION@ — source-wrapper distribution.** @RELEASE_NOTE@ No native executable is included or automatically downloaded. Build the matching runtime locally.

## Features

- Virtual bots, users, private chats, groups and supported channel interactions.
- Supported Bot API polling, selected local webhooks, keyboards, callbacks and media fixtures.
- Browser Studio for synthetic conversations and bounded API inspection.
- Repeatable scenarios, snapshots, fault injection, rate limits and virtual time.
- Supported Business permissions, Mini App fixtures, CloudStorage and virtual Stars payments (no real money).
- Python SDK with context-managed runtime lifecycle and optional aiogram integration.
- Local MCP tooling and no automatic production API fallback.

## Installation

Requirements: Python 3.10+, Git, and Go 1.27.5 or a newer supported security-patched toolchain. Initial Go dependency downloads may require internet access.

### 1. Build the matching runtime

```sh
git clone --branch @SOURCE_TAG@ https://github.com/js-senpai/tg-sandbox.git
cd tg-sandbox
go build -mod=readonly -o sandbox-sdk.exe ./cmd/sandbox
```

Keep the absolute path to the executable. The `.exe` filename is used on all platforms; on Linux/macOS it is a native executable, not a Windows binary.

### 2. Install the Python SDK

In your bot project's activated virtual environment:

```sh
python -m pip install tg-sandbox==@PY_VERSION@
```

For the optional aiogram adapter:

```sh
python -m pip install 'tg-sandbox[aiogram]==@PY_VERSION@'
```

Use the base SDK without extra dependencies if you do not need the aiogram adapter. Pin the exact SDK version and build the runtime from its matching source tag.

## Quick start

Save as `sandbox_test.py` and replace the example path with your local executable.

```python
from tg_sandbox import Sandbox

with Sandbox.start('/absolute/path/to/sandbox-sdk.exe') as sandbox:
    assert sandbox.bot_api('getMe')['is_bot']
    sandbox.send_message('/start')

    updates = sandbox.bot_api('getUpdates', timeout=0)
    incoming = updates[0]['message']
    assert incoming['text'] == '/start'

    sandbox.bot_api(
        'sendMessage',
        chat_id=incoming['chat']['id'],
        text='Hello from the local sandbox!',
    )
    assert [m['text'] for m in sandbox.messages()] == [
        '/start', 'Hello from the local sandbox!'
    ]
```

```sh
python sandbox_test.py
```

This example exercises a local Bot API roundtrip; it does not start an external bot framework or test your own handlers. The context manager stops its owned runtime.

## Connect your existing Python bot

Configure your bot client with the sandbox's synthetic credentials and local API endpoint. Keep your existing handlers unchanged. The following pinned versions passed selected integration scenarios:

| Framework | Verified version |
| --- | --- |
| aiogram | 3.34.0 |
| python-telegram-bot | 22.4 |

See the [Python integration guide](https://tg-sandbox.pages.dev/docs/integration/python/) and [versioned compatibility evidence](https://tg-sandbox.pages.dev/compatibility/). Full framework or Bot API parity is not claimed.

## Documentation

| Guide | Purpose |
| --- | --- |
| [Python installation](https://tg-sandbox.pages.dev/docs/installation/python/) | Build the runtime and install the SDK |
| [First test](https://tg-sandbox.pages.dev/docs/first-test/) | Exercise a virtual conversation |
| [Studio](https://tg-sandbox.pages.dev/docs/studio/) | Inspect chats and events |
| [Capabilities](https://tg-sandbox.pages.dev/docs/features/) | Check supported functionality |
| [Testing, CI & MCP](https://tg-sandbox.pages.dev/docs/automation/) | Automate repeatable tests |
| [API & architecture](https://tg-sandbox.pages.dev/docs/api/) | Understand local runtime and Control API |
| [Security](https://tg-sandbox.pages.dev/docs/security/) | Understand isolation and limits |
| [Troubleshooting](https://tg-sandbox.pages.dev/docs/troubleshooting/) | Diagnose local integration issues |

## Scope and security

TG Sandbox emulates a bounded HTTP Bot API subset, not a full Telegram client or MTProto implementation. Use synthetic credentials, keep local configuration private, and do not connect production accounts. No native executable or install-time download is included in this wrapper. No real money or payment processing.

## License

[Apache-2.0](https://github.com/js-senpai/tg-sandbox/blob/main/LICENSE). Third-party components retain their own licenses. Independent project; not affiliated with, endorsed by, or sponsored by Telegram.

Bug reports and contributions: [GitHub issues](https://github.com/js-senpai/tg-sandbox/issues).
