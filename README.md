# TG Sandbox

[Website](https://tg-sandbox.pages.dev/) · [Documentation](https://tg-sandbox.pages.dev/docs/) · [Compatibility](docs/COMPATIBILITY.md)

**Test the bot. Not your Telegram account.**

TG Sandbox is an independent local Telegram Bot API simulator and developer toolkit. It uses synthetic accounts and does not connect to Telegram by default.

## Standalone SDKs

TG Sandbox provides independent Node.js and Python engines with the same local HTTP contract. Check [npm](https://www.npmjs.com/package/tg-sandbox) and [PyPI](https://pypi.org/project/tg-sandbox/) for published versions. Both packages are published at version 0.2.1.

```sh
npm install tg-sandbox@0.2.1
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

```sh
python -m pip install tg-sandbox==0.2.1
```

```python
from tg_sandbox import Sandbox

with Sandbox.start() as sandbox:
    sandbox.send_message("/start")
    print(sandbox.messages())
```

Node.js requires 22.13 or newer with SQLite available. Python requires 3.10 or newer with sqlite3. For source installation and verification, see [native engine development](docs/NATIVE-ENGINES.md).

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
