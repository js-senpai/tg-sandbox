# Compatibility target matrix

Four pinned frameworks passed command dispatch, native polling lifecycle, callback button handling, text reply/edit/delete and reply keyboard interaction on Linux through the source SDK adapters. Other frameworks and broader untested behavior remain planned / unverified; later verified slices are listed below. Configurability alone does not imply compatibility. Pin exact framework versions before testing and publish CI evidence per version, platform and transport.

| Ecosystem | Framework | Integration approach |
| --- | --- | --- |
| Node | Telegraf | telegram.apiRoot |
| Node | grammY | client.apiRoot |
| Node | node-telegram-bot-api | baseApiUrl; verify major versions independently |
| Node | NestJS / nestjs-telegraf | Telegraf options through module configuration |
| Node | GramIO | API base URL; verify selected version |
| Python | aiogram 3 | TelegramAPIServer.from_base + AiohttpSession |
| Python | python-telegram-bot | base_url and base_file_url |
| Python | pyTelegramBotAPI / AsyncTeleBot | API helper URL configuration; avoid unsafe global mutation in parallel tests |
| Python | aiogram 2 | legacy session adapter; later |
| Any | Custom HTTP clients | explicit Bot API base URL and test token |
| Research | GramJS, Telethon, Pyrogram, Hydrogram, TDLib | MTProto, not Bot API; no compatibility claim |

## Verified slice — 2026-12-12

[CI evidence](https://github.com/js-senpai/tg-sandbox/actions/runs/48975084736), commit 3fd77bc77dd696aadcf6a70124e3092c8353c743. Node 22 / Python 3.12 on Linux. Each uses an actual compiled Go runtime, synthetic token, framework getUpdates, registered /start command handler, reply and acknowledgement.

| Framework | Tested version | Result |
| --- | --- | --- |
| Telegraf | 4.16.3 | PASS — commands, polling, inline callback, text lifecycle, reply keyboard |
| grammY | 1.35.0 | PASS — commands, polling, inline callback, text lifecycle, reply keyboard |
| aiogram | 3.18.0 | PASS — commands, polling, inline callback, text lifecycle, reply keyboard |
| python-telegram-bot | 21.11.1 | PASS — commands, polling, inline callback, text lifecycle, reply keyboard |

See [fixture instructions](../compatibility/README.md). Additional native polling evidence: [48976288901](https://github.com/js-senpai/tg-sandbox/actions/runs/48976288901). Callback roundtrip evidence: [48976572190](https://github.com/js-senpai/tg-sandbox/actions/runs/48976572190), commit 22bb49f63ae4d48d9220007581de2514f92e3c0f. SDK lifecycle and local installation tested separately on Linux x64, macOS ARM64, Windows x64. Framework integration outside Linux, broader version ranges and other API behavior remain unverified.

Message lifecycle evidence: [48978234192](https://github.com/js-senpai/tg-sandbox/actions/runs/48978234192), commit 70c7146fbaa757314e28ed3eecb99b8201761462. The four real framework handlers create a reply, edit it, delete it, send a keyboard, handle the button's text and remove the keyboard. This verifies the selected scenario, not every option or Telegram API version.

Multi-bot evidence: [48978936691](https://github.com/js-senpai/tg-sandbox/actions/runs/48978936691), commit 1dbfc10c2162b9272620bb4252ee38ca88415734. Telegraf and grammY run simultaneous native polling on two distinct bots within one runtime; each handles its own command and acknowledges its own update. All four single-bot framework regression scenarios passed. Simultaneous Python framework polling remains untested; Python SDK multi-bot lifecycle has separate evidence in STATUS.

## Remaining coverage
Test suite for each: getMe/init, polling and webhook where supported, command, callback, reply/edit/delete, multipart upload and download, error 400/403/429, shutdown and isolated concurrent instances. Business and payment tests only where framework version supports them.

SDK interfaces must be lazy-loaded/optional; never require all frameworks. Document adapter-specific behavior and any unsupported global configuration. Verify sources at pinned versions: https://docs.aiogram.dev/ ; https://docs.python-telegram-bot.org/ ; https://grammy.dev/ ; https://telegraf.js.org/ ; https://gramio.dev/ ; https://pytba.readthedocs.io/ .

## Recurring Stars fixture — historical implementation note
Four pinned frameworks now have an executable recurring-payment scenario. The harness creates a synthetic subscription link and controls virtual time/cancellation; each framework receives the real checkout, approves it, dispatches initial and renewal successful_payment and acknowledges offsets. The fixture asserts typed recurring flags and expiry in Python, raw fields through native handlers in Node, balance and distinct charges. Does not verify native wrappers for createInvoiceLink/editUserStarSubscription, all supported versions or upstream parity. CI pending.

## Security-upgrade candidate (2026-12-13)
Current fixture pins aiogram 3.34.0, aiohttp 3.14.5 and PTB 22.4, with Node framework pins unchanged. Candidate 49106038815 passed the Node job but failed aiogram getMe decoding because Bot API 10.5 now requires BotFullInfo capability flags. Added getMe-only projection with unsupported capabilities explicitly false; native Python regression pending. Historical versioned evidence above is not a claim that the old versions are security-supported or that the new Python versions have passed.

## Verified upgraded framework slice
[49112495805](https://github.com/js-senpai/tg-sandbox/actions/runs/49112495805) at 53238833b80bfb3e69d7636fa586bc7ee829f8ea passed both native jobs, including aiogram 3.34.0 (aiohttp 3.14.5), PTB 22.4, Telegraf 4.16.3 and grammY 1.35.0, on Linux with Go 1.27.5. This includes existing command, media, channel, Business where supported, Stars and native polling fixtures. Advisory run 49112495866 passed all five jobs. Exact audited locks were adopted and the locked integration regression passed at f451864 (see current baseline below). No full Bot API parity claim.

## Current locked integration baseline
[49139019655](https://github.com/js-senpai/tg-sandbox/actions/runs/49139019655) at f451864 passed both native jobs with committed locks. Telegraf 4.16.3, grammY 1.35.0, aiogram 3.34.0 (aiohttp 3.14.5) and python-telegram-bot 22.4. Linux fixtures only: command/media/channel/Business where supported/Stars and native polling scenarios, Node simultaneous multi-bot polling. Python 3.12 pins are not hash-pinned wheels. See [RC1 readiness](RC1-READINESS.md); no claim of all framework versions, non-Linux framework compatibility or installed-artifact framework tests.

## Independent package audit — 2026-12-19

An independent QA report for the published 0.2.1 packages records Linux tests with Telegraf 4.16.3, grammY 1.48.0, aiogram 3.34.0 and python-telegram-bot 22.8. This is external audit evidence, not a project CI run or an update to the locked versions above. It does not establish support for every method, version or platform.

## Node.js and Python SDK porting notes

The engines share HTTP behavior, while idiomatic SDK interfaces differ:

| Operation | Node.js | Python |
| --- | --- | --- |
| Calls | Promise-based / `async` | Synchronous |
| `messages()`, `users()`, `callbacks()` | Return promises | Return values directly |
| Media-group byte input | Item field `bytes` | Item field `data` |
| Mini App storage | `miniAppStorage(userId, url, operationObject)` | `mini_app_storage(user_id, url, operation, **fields)` |
| Framework adapters | `adapters.telegraf()` and `adapters.grammy()` | `adapters.ptb()` and `adapters.aiogram()` |

Use `asyncio.to_thread` when calling the synchronous Python SDK from an async application. Python async integrations use the framework's adapter/session surface; they do not make the Python SDK methods asynchronous.

Failed HTTP API calls raise an error with the HTTP `status`, Bot API `error_code` and wire `description` in both SDKs. For 429 responses, Node.js exposes `retryAfter` and Python exposes `retry_after` when Telegram supplies a valid retry delay.

The trusted `miniAppStorage(..., operation: "get")` fixture omits keys that are not stored, including after `remove`. The browser `CloudStorage.getItem` and `getItems` facade maps an omitted requested key to the empty string expected by the Mini App API.

## Persistence and subscription behavior

Optional SQLite persistence restores virtual state and each bot's token. Restarting a persistent sandbox keeps existing bot tokens valid, including tokens for additional bots. A database created by an older version that did not store credentials receives fresh tokens on its first open with this behavior; those tokens then persist across later restarts. Session control keys remain new for each process, so attach clients using the current session config.

For Stars subscriptions, `editUserStarSubscription(is_canceled=false)` removes a bot-side cancellation. It does not opt the user into auto-renew. The local subscription control returns 409 when auto-renew is explicitly re-enabled while `bot_canceled` remains true; clear that flag through the Bot API method first, then change auto-renew only when the test intends to model that separate user choice.
