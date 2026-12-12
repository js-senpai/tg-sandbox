# Native SDK development guide

Status: development-only, unpublished. The SDKs share the same Go runtime, startup protocol and HTTP Control API. They do not implement Telegram behavior separately. No Telegram account, BotFather token or internet connection to Telegram is needed.

## Source checkout

Build the native executable:
```sh
go build -o sandbox-sdk.exe ./cmd/sandbox
```
Use the explicit executable path in the examples below. Packaged development artifacts can omit the path. Package names are provisional and not published.

### Node.js (22+)

```js
import { Sandbox } from './sdk/node/index.mjs';

const sandbox = await Sandbox.start({ binary: './sandbox-sdk.exe' });
try {
  await sandbox.sendMessage('/start');
  console.log(await sandbox.messages());
} finally {
  await sandbox.stop();
}
```

CommonJS uses require('./sdk/node/index.cjs'). Type declarations are provided. Telegraf constructor options: sandbox.adapters.telegraf(); grammY constructor options: sandbox.adapters.grammy(). Use sandbox.token for the synthetic bot token, never a production token. The adapters do not own the bot lifecycle; start/stop your framework separately.

### Python (3.10+)

Set PYTHONPATH to sdk/python or install an unpublished development wheel in an isolated environment.

```python
from tg_sandbox import Sandbox

with Sandbox.start("./sandbox-sdk.exe") as sandbox:
    sandbox.send_message("/start")
    print(sandbox.messages())
```

The SDK is synchronous. Async applications can use asyncio.to_thread to call SDK operations. sandbox.adapters.aiogram() lazily imports aiogram and constructs an AiohttpSession; the caller owns its lifecycle. sandbox.adapters.ptb() returns base_url and base_file_url options for ApplicationBuilder. Both use sandbox.token.

## Lifecycle and safety

- start launches one independent child on a random IPv4 loopback port; a versioned machine-readable startup record provides API root, synthetic bot token and control key.
- attach validates the loopback origin and both credentials; it verifies readiness, protocol version and actual endpoints. Closing an attached client does not terminate the owner.
- stop/close terminates an owned process and prevents further requests through that client. Explicit lifecycle cleanup is required; no guarantee of cleanup after an abrupt host crash.
- config contains local credentials; never log or commit it. Bot API calls do not follow redirects or use proxy configuration. Only explicit loopback URLs are accepted.
- botApi/bot_api accepts method names and JSON parameters, not arbitrary URLs. Unsupported methods are rejected by the runtime.
- The current SDK supports the M0 runtime and early M1 callbacks: one bot, one private chat, bounded in-memory state, no durable database or webhook delivery.

## Development packaging spike

```sh
python -m pip install setuptools==75.8.0 wheel==0.45.1
python scripts/package-sdk.py
python scripts/test-installed-sdk.py
```

The script builds a native Go executable with CGO disabled for the host, packages it into the platform-specific npm runtime package and a platform-tagged Python wheel, and produces SHA-256 manifest data in dist/sdk. It does not publish. The root npm SDK uses optionalDependencies with OS/CPU selectors; the Python wheel includes the executable. Install both npm tarballs locally with npm install --offline --ignore-scripts and the wheel with pip install --no-index --no-deps. The smoke harness does this in isolated temporary environments. After installation use Sandbox.start() without an executable path.

Native Linux wheel tags are not manylinux certification. macOS and Windows tags are architecture-specific. Actual tested OS/architecture combinations are recorded by CI; additional architectures and release signing are not implied. No public package names or registry release are authorized.

## Verification

```sh
# Set TG_SANDBOX_BINARY to the absolute path of the compiled executable.
node --test sdk/node/test/*.test.cjs
# Set PYTHONPATH=sdk/python (platform-specific shell syntax).
python -m unittest discover -s sdk/python/tests -v
```

See docs/STATUS.md and the CI runs for verified results. Source-only SDK tests check real child processes, attach/stop ownership, isolation, synthetic credential validation and message roundtrips. Native framework lifecycle and callback scenarios through SDK adapters passed for four pinned framework versions on Linux. See docs/COMPATIBILITY.md.


## Simulate an inline button

A bot sends a message with reply_markup.inline_keyboard containing callback_data buttons. The test client selects a real stored button using message ID, zero-based row and column. This enqueues a callback_query update when subscribed. The bot can answer using answerCallbackQuery and the test can inspect the actual stored answer.

Node: await sandbox.clickButton(messageId, 0, 0); await sandbox.callbacks(). Python: sandbox.click_button(message_id, 0, 0); sandbox.callbacks(). The click returns the callback query object. No arbitrary callback data injection. Current slice supports text and show_alert answers; nonzero cache_time, URL/Web App buttons and expiry are unsupported. State is in-memory. Studio rendering is deferred.
