# TG Sandbox for Node.js

Run a local Telegram Bot API sandbox directly in Node.js. The package includes the HTTP server, control API and Studio. No separate executable or Go installation is required.

## Requirements

Node.js 22.13 or newer. Persistent storage uses the built-in `node:sqlite` module, which may emit an experimental warning on some Node versions.

## Installation

Install the published package from [npm](https://www.npmjs.com/package/tg-sandbox) when version 0.2.3 is available.

```sh
npm install --save-dev tg-sandbox@0.2.3
```

For development from a checkout, run `npm install /path/to/tg-sandbox/sdk/node`.

## First test

```js
import assert from 'node:assert/strict';
import { Sandbox } from 'tg-sandbox';

const sandbox = await Sandbox.start();
try {
  await sandbox.sendMessage('/start');
  const updates = await sandbox.botApi('getUpdates', { timeout: 0 });
  await sandbox.botApi('sendMessage', {
    chat_id: updates[0].message.chat.id,
    text: 'Hello!',
  });
  assert.deepEqual((await sandbox.messages()).map(m => m.text), ['/start', 'Hello!']);
} finally {
  await sandbox.stop();
}
```

Use `sandbox.studioUrl` to open the local Studio. The server listens on loopback and uses synthetic bot credentials. Keep `sandbox.config` private. `Sandbox.attach(config)` connects to an existing sandbox without taking ownership of it.

Pass `{ databasePath: './sandbox.sqlite' }` to persist state and bot tokens. Existing tokens, including tokens for additional bots, remain valid after restart. A database created by a version that did not store tokens receives fresh tokens on first open, then retains them on subsequent restarts. The session control key remains process-local, so attach clients with the current `sandbox.config`. Use a private directory and a single writer for each database. The new database format does not open databases created by the Go runtime.

## Features

The SDK exposes virtual users and bots, message and keyboard fixtures, groups, Business, Mini Apps, virtual Stars, scenarios, snapshots, faults, and local webhook authorization. Webhooks and Mini App destinations require explicit loopback authorization. No production Telegram connection is made automatically.

The sandbox implements a bounded HTTP Bot API subset. It does not implement MTProto or real payments. See the [documentation](https://tg-sandbox.pages.dev/docs/) and [compatibility guide](https://tg-sandbox.pages.dev/compatibility/) for verified behavior.

Node SDK calls return promises. When porting examples from Python, note that media-group items use `bytes` here (`data` in Python), and `miniAppStorage` accepts one operation object. The compatibility guide lists these interface differences.

Failed API calls reject with an `Error` that includes `status`, `error_code` and the Bot API `description`. For a valid 429 retry delay, use `retryAfter`.

## Development

From the repository root, run `node --test sdk/node/test/*.test.cjs`. The tests bind loopback ports. The engine CLI is available as `node sdk/node/engine-cli.cjs -port 0 -json` and emits local connection details on stdout.

## Verify the package locally

Run `npm pack` in `sdk/node`, then install the resulting tarball in a clean project with `npm install /path/to/tg-sandbox-0.2.3.tgz`. Installing the source directory may create a symlink and does not verify the package contents.
