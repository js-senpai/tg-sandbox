# Current project state

Last updated: 2026-12-12. Branch: feat/blue-studio-m0; draft PR #1. Main remains unchanged.

## Owner direction
Functionality first: protocol behavior, SDKs, real framework integration, Business and automation before final design. Existing blue Studio remains a debugging surface. No visual changes in the current slice.

## M0 — implementation exit evidence obtained; independent review pending
- One isolated Go runtime per process, one synthetic bot/private chat, bounded memory, JSON startup, loopback-only Bot API and authenticated Control API. Immediate/cancellable polling up to 50 seconds, offsets, sticky update filters, command entities, getWebhookInfo/deleteWebhook bootstrap. No external Telegram fallback or actual webhook delivery.
- Node CJS/ESM SDK with TypeScript declarations and synchronous Python SDK: start/attach/stop ownership, local API and adapters for four frameworks. Native polling lifecycle verified on Linux: Telegraf 4.16.3, grammY 1.35.0, aiogram 3.18.0, python-telegram-bot 21.11.1. [CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48976288901), commit 29d1ac731f18b3dd6d375e4e24f70b6a899ed053.
- Unpublished npm SDK/runtime tarballs and Python native wheels: clean offline installation and launch passed Linux amd64, macOS arm64, Windows amd64 in [run 48975920938](https://github.com/js-senpai/tg-sandbox/actions/runs/48975920938) and [diagnostic run 48975998271](https://github.com/js-senpai/tg-sandbox/actions/runs/48975998271). Initial Windows Python HTTP failure in run 48975783989 did not reproduce in two subsequent runs; root cause unconfirmed. Retain regression monitoring. No manylinux claim, no other architecture guarantee.
- M0 technical gates for scoped development prototype are satisfied. Independent review, broader platform/version coverage and publication are not completed.

## M1 — interactive messages started
- Callback-only inline keyboard markup on sendMessage, authenticated click by message ID/row/column, actual callback_query update, sticky filter for message and callback_query, answerCallbackQuery with text/show_alert and observable answer state. Node clickButton/callbacks, Python click_button/callbacks. Invalid buttons, unknown callback IDs and unsupported markup rejected. No UI button rendering yet; no URL/web app buttons, reply keyboards, edit/delete, expiry or nonzero callback cache behavior.
- RED: [48976366371](https://github.com/js-senpai/tg-sandbox/actions/runs/48976366371) failed two new tests as expected. GREEN: [48976458276](https://github.com/js-senpai/tg-sandbox/actions/runs/48976458276) passed nine Go tests with race detector, vet, build and process smoke.
- Commit 22bb49f63ae4d48d9220007581de2514f92e3c0f: [framework CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48976572190) passed all four real framework native polling + callback scenarios; [SDK CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48976572299) passed 3 Node and 3 Python tests on each of three OSes (18 total executions); [runtime CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48976572183) and [foundation CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48976572185) passed. [Packaging regression](https://github.com/js-senpai/tg-sandbox/actions/runs/48976572204) at handoff: package (windows-latest): success; package (macos-latest): success; package (ubuntu-latest): success.
- Self-review only; independent specialist delegation unavailable. GitHub Actions is verification environment. No upstream Telegram contract comparisons, full parity, merge, publication or deployment.
- Next: state/domain refactor and SQLite persistence, virtual users/bots/chats, then reply/edit/delete, reply keyboards, webhook delivery and file transport. Business vertical slice early. Preserve existing SDK/control contracts and test failure paths. No final design work.

Owner decisions pending: license, final package names, canonical hostname, release approval. Resume via docs/ROADMAP.md, docs/COMPATIBILITY.md, docs/SDK.md and latest execution plans.
