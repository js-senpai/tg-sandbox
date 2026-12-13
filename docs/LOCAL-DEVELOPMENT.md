# Local development — unreleased runtime

This is an unreleased local runtime with optional SQLite storage. Requires Go 1.27.5 or newer supported security-patched toolchain. From source:

```sh
go run ./cmd/sandbox
```

Open the printed Studio URL; enter the printed **synthetic control key** into Studio. The key stays in page memory. Send /start. With a second terminal use the printed bot token, not a production token:

```sh
curl -X POST "http://127.0.0.1:7777/bot<SYNTHETIC_TOKEN>/getUpdates" -H 'Content-Type: application/json' -d '{}'
curl -X POST "http://127.0.0.1:7777/bot<SYNTHETIC_TOKEN>/sendMessage" -H 'Content-Type: application/json' -d '{"chat_id":100001,"text":"Hello!"}'
```

The Studio displays the actual stored reply. No automatic bot response is fabricated. The runtime supports getMe, getUpdates (immediate or long polling up to 50 seconds, offset and limit, sticky allowed_updates), sendMessage with text, same-chat replies, inline and text-only reply keyboards, editMessageText, editMessageReplyMarkup, deleteMessage, answerCallbackQuery, getWebhookInfo, deleteWebhook, and authenticated control message/callback/keyboard endpoints; unsupported methods and parameters fail explicitly. Up to 32 bot partitions, each with independent virtual private chats and queues; bounded state, optional SQLite persistence. Selected local media, explicitly authorized loopback webhook delivery, groups/channels, Business, Mini App and synthetic Stars behavior are also implemented; consult [SDK.md](SDK.md) for limits. Full framework/API coverage is not claimed. Four pinned frameworks passed native polling and callback scenarios; see [compatibility](COMPATIBILITY.md). Bind is loopback only. Use separate processes for independent environments. Terminal credentials are local and ephemeral; do not share logs.

```sh
go test -race -v ./...
go vet ./...
go build ./cmd/sandbox
```

Click callbacks through the SDK or POST /sandbox/v1/callbacks with message_id, row and column (zero-based); GET the same path for answer state. Studio provides synthetic bot/user/conversation selection, inline and reply keyboard interaction and local automation controls. See SDK.md. The embedded Studio uses local HTML/CSS/JS; no React migration is required by this guide. The public Pages build remains separate.


## Persistent mode

```sh
go run ./cmd/sandbox -db ./sandbox.sqlite
```
Use one process per database. Fresh credentials are printed each start. Stop the first process before reopening; stale writes are rejected rather than overwritten. The file contains synthetic state in the legacy default snapshot and additional per-bot records, not real Telegram credentials. Back up the stopped database before upgrades. No encryption at rest is provided. Default startup without -db remains ephemeral. Use SDK account methods for additional private chats. Do not commit test databases.

## Private message lifecycle

Use reply_parameters.message_id (or legacy reply_to_message_id) for same-chat text replies. Edits target bot-owned messages only; inline markup can be replaced or removed. Private message deletion is limited to messages younger than 48 hours. History reflects mutations, while already enqueued update and nested reply payloads remain historical snapshots. Reply keyboard state is separate from Message.reply_markup and is available via GET /sandbox/v1/keyboards?chat_id=100001; POST with chat_id, row and column presses a text button. Both require the control key. Studio exposes selected keyboard interactions; direct SDK/HTTP access remains available. See SDK.md for limits.

## Multiple bots

The authenticated Control API accepts POST /sandbox/v1/bots with first_name and username. GET lists bot profiles without tokens; GET /sandbox/v1/bots/{id} returns the local token for that bot. Scope messages, users, callbacks and keyboards by prefixing their path with /sandbox/v1/bots/{id}. Unscoped API paths target the default bot; Studio has a bot selector. Bot API uses the same server origin and each bot's own token. All control clients share environment-wide authority. New user IDs are environment-wide; explicitly attached shared identities and per-bot memberships are supported. Legacy identities and the default fixture user have scoped compatibility behavior; see SDK.md. Never log local credentials.


### Private database files
Use a trusted private directory. New database files are created with mode 0600. Existing database and SQLite sidecars must be regular non-symlink files and have no group/other permission bits on Unix. Review and back up an existing file before manually restricting its permissions. Windows users must secure the directory ACL themselves. This is not protection against hostile concurrent path replacement or untrusted databases. See [security review](SECURITY.md).

## Upgrade and rollback policy (unreleased)
Stop all sandbox processes using the database. In a trusted private directory, preserve the old executable and a private backup of the stopped SQLite file; if any SQLite journal/WAL/SHM sidecars remain, do not copy the main file alone. Keep the original backup unchanged. Test migration using a separate copy first. A schema-v2 database is not supported by the historical v1 runtime. To roll back, stop the new executable, retain its database separately, restore a copy of the pre-upgrade backup to a private path, then start the old executable with that path. Post-upgrade writes are not merged into the old schema. Obtain fresh synthetic credentials on each restart. No in-place downgrade or guarantee for arbitrary versions. The [upgrade workflow](https://github.com/js-senpai/tg-sandbox/actions/runs/49131176957) passed on Linux at c0a5efa against historical fixture 1dbfc10. No general version or cross-platform rollback guarantee.
