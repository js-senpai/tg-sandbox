# Current project state

Last updated: 2026-12-12. Branch: feat/blue-studio-m0; draft PR #1. Main remains unchanged.

## Owner direction
Functionality first. Prioritize protocol behavior, SDKs, framework integration, Business and automation. Keep the existing blue Studio as a debugging surface; defer landing/Studio visual redesign and polish until functionality is stable.

## Foundation and M0 (in progress)
- Foundation, English docs and seven agent roles across four hosts are present. Blue branding and initial Studio from the previous slice remain intact.
- Bounded in-memory Go runtime: one synthetic bot/private chat per process, getMe, text sendMessage, immediate/cancellable long polling up to 50 seconds, positive/negative offsets, limit, sticky allowed_updates for message, slash command entities, polling bootstrap getWebhookInfo/deleteWebhook and authenticated control message API. No external Telegram fallback. Actual webhook delivery is not implemented.
- Polling conflict policy: overlapping request rejected with 409; upstream parity for conflict semantics is not verified. Only message updates and initial ASCII slash commands implemented.
- Real framework command-handler roundtrip passed on Linux: Telegraf 4.16.3, grammY 1.35.0, aiogram 3.18.0, python-telegram-bot 21.11.1. Tests call actual library getUpdates and dispatch to actual registered command handlers. They are not continuous polling lifecycle or full compatibility tests.
- Evidence: implementation and fixtures commit 3fd77bc77dd696aadcf6a70124e3092c8353c743. [Runtime CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48975084721): 7 Go tests, race, vet, build, process smoke passed. [Framework CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48975084736): both Node and Python jobs passed all four fixtures. [Foundation CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48975084666): passed. [RED](https://github.com/js-senpai/tg-sandbox/actions/runs/48974853524): four new tests failed on baseline as expected.
- Local clone unavailable (DNS); tests ran in GitHub Actions. No independent agent or browser QA available in this session. No merge, publication or deployment.
- Next: SDK launch/attach/stop and machine-readable startup handshake, native full polling lifecycle fixtures, cross-platform binary packaging/install spike. Then M1 state/queues, callback, reply/edit/delete, files, webhook delivery, groups and permissions. Business follows early. M0 exit gate remains open; no published SDK, SQLite, Business, MCP or Mini Apps.
- Owner decisions pending: license, final package names, canonical hostname and release approval.

Resume using docs/ROADMAP.md, docs/COMPATIBILITY.md, CHANGELOG.md and docs/plans/2026-12-12-functional-first-polling.md.

