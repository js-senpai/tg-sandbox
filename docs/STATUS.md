# Current project state

Last updated: 2026-12-12

## Foundation
- Main baseline: 8f97985bf7472ea435ad767cf467224c454ac559. Foundation CI [48973451934](https://github.com/js-senpai/tg-sandbox/actions/runs/48973451934) passed: seven roles across four hosts, three website tests, four-page build.
- User requested Telegram-inspired blue for both marketing site and Studio. Brand updated on feat/blue-studio-m0; see docs/DESIGN.md.

## M0 — in progress
- Source-only, bounded in-memory Go runtime: one synthetic bot, one private chat, getMe, immediate getUpdates with nonnegative offset and limit, text-only sendMessage, authenticated control message API, loopback server with ephemeral credentials.
- Embedded responsive Studio sends and reads actual runtime messages. Business, Premium and groups are explicitly planned. Plain HTML/CSS/JS for the first slice; React remains the expanded Studio target.
- Implementation commit 400930a5af5a54101227cbf405303d6e7583410e: [runtime CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48974147941) passed three Go tests with race detector, go vet and go build.
- Documentation and process smoke added in 6383b403108578ff212e18ae99b771a5d4fb50ca; [foundation CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48974261932) passed. [Process smoke CI](https://github.com/js-senpai/tg-sandbox/actions/runs/48974261907) is the source of truth for its result.
- Test-first evidence: [RED](https://github.com/js-senpai/tg-sandbox/actions/runs/48973894926) failed because New was undefined.
- Local clone unavailable (DNS); independent specialist review and browser visual/accessibility QA not performed. No claim of verified Telegram/framework compatibility.
- Next: complete M0 with actual four framework fixtures, supported polling semantics and cross-platform SDK lifecycle/packaging spike. Add UI browser tests. No SQLite, long polling, webhooks, callbacks, Business, MCP, SDK or published packages yet.
- No production deployment or merge performed. Owner decisions pending: license, final package names, canonical hostname, release approval.

Use git history, CI evidence, CHANGELOG.md and docs/plans/2026-12-12-blue-studio-m0.md to resume.
