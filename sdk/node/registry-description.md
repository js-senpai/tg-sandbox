# TG Sandbox — Local Telegram Bot API Emulator

> Historical template for the Go source-wrapper release. The independent Node.js package uses README.md.

**Test the bot. Not your Telegram account.**

[Documentation](https://tg-sandbox.pages.dev/docs/) · [Website](https://tg-sandbox.pages.dev/) · [GitHub](https://github.com/js-senpai/tg-sandbox) · [Compatibility](https://tg-sandbox.pages.dev/compatibility/) · [Issues](https://github.com/js-senpai/tg-sandbox/issues)

TG Sandbox is an open-source, local-first Telegram Bot API emulator and testing toolkit for Node.js developers. Simulate virtual users, chats, commands and callbacks, test error handling, and inspect bot behavior without real Telegram accounts or production credentials. Python, CI and local AI-agent workflows share the same Go runtime.

> **Version @NPM_VERSION@ — source-wrapper distribution.** @RELEASE_NOTE@ No native executable is bundled or automatically downloaded. Build the matching Go runtime locally before using this package.

## Features

- Virtual bots, users, private chats, groups, supported channel and keyboard interactions.
- Bot API polling, selected local webhooks, media fixtures and message lifecycle.
- Browser Studio with synthetic conversations and a bounded API inspector.
- Scenario replay, snapshots, fault injection, rate limits and virtual time.
- Supported Business permissions, Mini App fixtures, CloudStorage and virtual Stars payments (no real money).
- TypeScript declarations, ESM and CommonJS entry points, framework adapter settings.
- Local MCP tools for coding agents; no automatic production API fallback.

## Installation

Requirements: Node.js 22+, Git, and Go 1.27.5 or a newer supported security-patched toolchain. Initial Go dependency downloads may require internet access.

### 1. Build the matching local runtime

```sh
git clone --branch @SOURCE_TAG@ https://github.com/js-senpai/tg-sandbox.git
cd tg-sandbox
go build -mod=readonly -o sandbox-sdk.exe ./cmd/sandbox
```

Keep the absolute executable path. The `.exe` filename is used consistently across platforms; on Linux and macOS it is a native executable, not a Windows binary.

### 2. Install in your Node.js project

```sh
npm install --save-dev tg-sandbox@@NPM_VERSION@
```

Pin the exact version so the SDK and locally built runtime match.

## Quick start

Save as `sandbox-test.mjs`. Replace the example path with your locally built executable.

```js
import assert from 'node:assert/strict';
import { Sandbox } from 'tg-sandbox';

const sandbox = await Sandbox.start({
  binary: '/absolute/path/to/sandbox-sdk.exe',
});

try {
  assert.equal((await sandbox.botApi('getMe')).is_bot, true);
  await sandbox.sendMessage('/start');

  const updates = await sandbox.botApi('getUpdates', { timeout: 0 });
  const incoming = updates[0].message;
  assert.equal(incoming.text, '/start');

  await sandbox.botApi('sendMessage', {
    chat_id: incoming.chat.id,
    text: 'Hello from the local sandbox!',
  });

  assert.deepEqual(
    (await sandbox.messages()).map(message => message.text),
    ['/start', 'Hello from the local sandbox!'],
  );
} finally {
  await sandbox.stop();
}
```

```sh
node sandbox-test.mjs
```

This example exercises a local Bot API roundtrip. It does not start an external bot framework or test your own bot handlers.

## Connect your existing bot

Use the synthetic token and adapter settings to configure your existing client. Keep the handlers unchanged and direct requests to the local endpoint.

| Framework | Verified version |
| --- | --- |
| Telegraf | 4.16.3 |
| grammY | 1.35.0 |

These are selected integration scenarios, not a guarantee of full compatibility. See [Node.js integration](https://tg-sandbox.pages.dev/docs/integration/node/) and [framework test evidence](https://tg-sandbox.pages.dev/compatibility/).

## Documentation

| Guide | What you can do |
| --- | --- |
| [Installation](https://tg-sandbox.pages.dev/docs/installation/node/) | Build and start the runtime |
| [First test](https://tg-sandbox.pages.dev/docs/first-test/) | Test a virtual conversation |
| [Studio](https://tg-sandbox.pages.dev/docs/studio/) | Inspect chats and events |
| [Capabilities](https://tg-sandbox.pages.dev/docs/features/) | Check supported functionality |
| [Testing, CI & MCP](https://tg-sandbox.pages.dev/docs/automation/) | Automate repeatable tests |
| [API & architecture](https://tg-sandbox.pages.dev/docs/api/) | Understand runtime and Control API |
| [Security](https://tg-sandbox.pages.dev/docs/security/) | Understand isolation and limits |
| [Troubleshooting](https://tg-sandbox.pages.dev/docs/troubleshooting/) | Diagnose integration issues |

## Scope and security

TG Sandbox emulates a bounded HTTP Bot API subset. It is not a complete Telegram client, MTProto implementation, or production replacement. Use synthetic credentials, keep local configuration private, and stop owned runtimes in `finally`. No real payments or account access are required. No native executable or install-time download is included in this wrapper.

## License

[Apache-2.0](https://github.com/js-senpai/tg-sandbox/blob/main/LICENSE). Third-party components retain their own licenses. Independent project; not affiliated with, endorsed by, or sponsored by Telegram.

Bug reports and contributions: [GitHub issues](https://github.com/js-senpai/tg-sandbox/issues).
