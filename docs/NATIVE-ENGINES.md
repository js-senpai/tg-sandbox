# Native engine development

This checkout contains standalone Node.js and Python engines. The instructions below install builds from source. For registry installations, check [npm](https://www.npmjs.com/package/tg-sandbox) and [PyPI](https://pypi.org/project/tg-sandbox/) for the required version. Historical wrappers remain available from the RC1 release.

## Run from source

Node.js requires version 22.13 or newer with `node:sqlite` available. In a local project, install the package from this checkout and import `Sandbox` from `tg-sandbox`.

```sh
npm install /path/to/tg-sandbox/sdk/node
```

```js
import { Sandbox } from 'tg-sandbox';
const sandbox = await Sandbox.start();
try {
  await sandbox.sendMessage('/start');
} finally {
  await sandbox.stop();
}
```

Python requires version 3.10 or newer with the `sqlite3` module. Install the package in a virtual environment.

```sh
python -m pip install /path/to/tg-sandbox/sdk/python
```

```python
from tg_sandbox import Sandbox

with Sandbox.start() as sandbox:
    sandbox.send_message("/start")
```

Both engines bind to IPv4 loopback and generate synthetic credentials. Keep the returned configuration private. The control API requires its local key. The Studio is available at the URL exposed by the SDK. Explicitly close the owner when finished.

## Storage

An optional database path enables persistence in the new versioned format. Each engine owns its format. Do not open a Python database with Node.js, or the reverse. Do not point either engine at a Go database. The first release does not include a Go database importer. Keep the matching Go release to read historical databases. Use a private directory and a single active writer per database. A stale writer fails when it attempts to persist a mutation.

Persistence restores virtual state and each bot's token, so existing Bot API clients remain authenticated after a database-backed restart. Databases created by an older version that did not store credentials receive fresh bot tokens on first open, and retain those tokens on later restarts. The session control key remains process-local; use the current `sandbox.config` when attaching a client.

## SDK connections and integrations

The owning client starts and stops the engine. `Sandbox.attach(config)` connects to an existing engine and leaves it running when closed. Keep the configuration private because it contains a control key. Scoped clients returned by `forBot` or `for_bot` also leave the engine running.

Use `sandbox.adapters.telegraf()` or `sandbox.adapters.grammy()` as the Node framework options. Python provides `sandbox.adapters.ptb()` and `sandbox.adapters.aiogram()`. The application owns its framework polling loop. Python SDK calls are synchronous and can be used from async applications through `asyncio.to_thread`.

`Sandbox.start()` waits for engine readiness (10 seconds by default). Framework startup is separate: its first `getUpdates` long poll may wait for the requested timeout, up to the supported 50 seconds, before returning. This can look like a pause while the framework is starting; it does not mean the sandbox failed to start.

The package READMEs contain first-test examples. The supported API is a bounded HTTP subset. The engines do not implement MTProto, connect to production Telegram, or process real payments.

## Local Studio and MCP

Open `sandbox.studioUrl` or `sandbox.studio_url` for the local Studio. Enter the control key only into the local page. For MCP, set `TG_SANDBOX_API_ROOT` and `TG_SANDBOX_CONTROL_KEY` privately in the host environment and run `tg-sandbox-mcp` from the installed package environment. Set `TG_SANDBOX_MCP_READ_ONLY=1` to limit available tools. See [MCP](MCP.md) for the tool scope. The adapter connects to an already running engine.

## Security and troubleshooting

Both engines bind to IPv4 loopback. Webhook and Mini App destinations require explicit authorization. Keep credentials and fixture data synthetic. If startup fails, check that the runtime provides SQLite and that the database directory and file are private and writable. Close other writers before reopening a database. If an attached client fails its handshake, check that the owner is still running and that the configuration belongs to that session.

## Shared contract checks

Run the same HTTP scenarios against each engine from the repository root.

```sh
TG_SANDBOX_ENGINE='["node","sdk/node/engine-cli.cjs"]' python3 -m unittest discover -s tests/contract -v
PYTHONPATH=sdk/python TG_SANDBOX_ENGINE='["python3","-m","tg_sandbox.engine_cli"]' python3 -m unittest discover -s tests/contract -v
```

MCP checks require `TG_SANDBOX_MCP` as a JSON argument array. For example, use `["node","sdk/node/mcp.cjs"]` or `["python3","-m","tg_sandbox.mcp"]` with `PYTHONPATH=sdk/python`. A skipped contract is not a pass.

Run language tests and the website checks as well.

```sh
node --test node/test/*.test.cjs sdk/node/test/*.test.cjs
PYTHONPATH=sdk/python python3 -m unittest discover -s sdk/python/tests -v
node --test site/tests/*.test.mjs
node site/build.mjs
```

## Release preparation

Routine CI tests all configured Node.js and Python versions on Linux, one version per language on Windows, and clean package installation on both. macOS checks are available through local execution of the language and installation checks.

The `engines.yml` workflow checks the packages and shared contracts. The `publish-engines.yml` workflow prepares and verifies artifacts for a separately tagged Node or Python release. Publication requires an explicit workflow dispatch and the configured registry authorization. See [registry publishing](REGISTRY-PUBLISHING.md) for the historical source wrapper process and check the new workflow before a release.

The former Go workflows and release evidence are available in Git history. Current CI compares the two standalone engines against the same behavior fixtures and method inventory.
