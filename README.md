# TG Sandbox

[Website](https://tg-sandbox.pages.dev/) · [Documentation](https://tg-sandbox.pages.dev/docs/) · [Compatibility](docs/COMPATIBILITY.md)

**Test the bot. Not your Telegram account.**

TG Sandbox is an independent local Telegram Bot API simulator and developer toolkit. It uses synthetic accounts and does not connect to Telegram by default.

## Native engines under development

The approved migration targets independent Node.js and Python engines in one repository. Both packages are intended to cover the current Go feature set before release. See [the migration plan](docs/plans/2026-12-18-native-engines.md) for progress and remaining checks.

From this checkout, install the Node package in a local project.

```sh
npm install ./sdk/node
```

```js
import { Sandbox } from 'tg-sandbox';

const sandbox = await Sandbox.start();
try {
  await sandbox.sendMessage('/start');
  console.log(await sandbox.messages());
} finally {
  await sandbox.stop();
}
```

For Python, install from the checkout in an isolated environment.

```sh
python -m pip install ./sdk/python
```

```python
from tg_sandbox import Sandbox

with Sandbox.start() as sandbox:
    sandbox.send_message("/start")
    print(sandbox.messages())
```

Node.js requires its SQLite module, available in Node 22.13 or newer. Python requires sqlite3. These development packages are not yet published to the registries. See [native engine development](docs/NATIVE-ENGINES.md).

## Published source wrappers

The published [npm RC1](https://www.npmjs.com/package/tg-sandbox/v/0.1.0-rc.1) and [PyPI RC1](https://pypi.org/project/tg-sandbox/0.1.0rc1/) use the Go runtime. Their installation and binary path instructions remain in the [source release](https://github.com/js-senpai/tg-sandbox/tree/v0.1.0-rc.1). Existing releases remain available.

## Project guides

- [Product specification](docs/PRODUCT.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Delivery roadmap](docs/ROADMAP.md)
- [SDK guide](docs/SDK.md)
- [MCP](docs/MCP.md)
- [Agent instructions](AGENTS.md)
- [Project status](docs/STATUS.md)

## Website preview

```sh
node --test site/tests/*.test.mjs
node site/build.mjs
python -m http.server 8080 --directory site/dist
```

Open http://localhost:8080. Set SITE_URL to the HTTPS production origin when building for deployment.

TG Sandbox is independent and not affiliated with Telegram. Original project code is licensed under [Apache License 2.0](LICENSE). Third party components retain their licenses. See the [brand policy](docs/TRADEMARKS.md).
