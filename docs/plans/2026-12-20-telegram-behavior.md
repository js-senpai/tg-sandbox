# Telegram behavior corrections

Baseline: `e538730e23cbbee8b05b44b108e5376d1c05ece4` on `codex/remove-go-site-mentions`.

Goal: reproduce and correct incoming group URL entities and child-bot Business connection failures across both native engines, then assess supported Bot API scenarios against documented behavior.

Acceptance: ordinary HTTP(S) links produce UTF-16 URL entities in incoming group updates; existing entity handling and tenant isolation remain intact. A valid child-bot Business connection can be established through its SDK and routed to the correct bot, while unauthorized operations remain rejected. Shared regressions run on both engines. Existing language suites and applicable shared contracts pass. Document verified compatibility and specific remaining limitations.

Assignments: Node engine/SDK tests, Python engine/SDK tests, and independent shared contracts/behavior QA. Team Lead owns integration, documentation and final verification. No release or deployment in scope. Rollback: revert the scoped changes.

Progress: baseline and existing SDK coverage inspected; independent reproductions and audit in progress.

## Completed implementation and independent review

- Node and Python reproduce both owner-attachment HTTP 403 and missing URL entities before the fixes. Shared tests verify UTF-16 offsets, punctuation, multiple URLs, commands, update payloads and history, private/group/channel/Business text, and edit cleanup.
- Account-global owner mode now propagates on attach and reconciles missing projections on database open and snapshot restore. The bot-specific eligibility and connection settings remain independent. Existing linked owner changes revoke both connections and unrelated accounts with equal fixture IDs remain separate.
- The independent QA review identified case-sensitive dispatch against the official Bot API contract. Both engines returned 404 for `GETME` before the fix. A subsequent multipart regression reproduced a Node 400 on a mixed-case upload method field and passed after normalization. Unknown and mismatched methods retain errors.

## Local verification

Executed on macOS ARM64 with Node 24.5.0 and Python 3.11.15. All commands listed below exited 0. The initial Python framework invocation on Python 3.11.2 failed in dependency typing internals (`FailFast` unhashable). Retrying on 3.11.15 with the exact committed framework dependency versions passed.

| Command / fixture | Result |
| --- | --- |
| `node --test sdk/node/test/*.test.cjs node/test/*.test.cjs` | 50/50, no skips |
| `PYTHONPATH=sdk/python python -m unittest discover -s sdk/python/tests -v` | 58/58 |
| `python -m unittest discover -s tests/contract -v` with respective `TG_SANDBOX_ENGINE` and `TG_SANDBOX_MCP` commands from `docs/NATIVE-ENGINES.md` | 29/29 per engine, no skips |
| `python scripts/compare-native-engines.py --reference '["node","sdk/node/engine-cli.cjs","-port","0","-json"]' --engine '["python","-m","tg_sandbox.engine_cli"]'` | 49/49 scenario responses and 47/47 method-validation responses matched |
| `node scripts/framework-smoke.mjs node` and `node scripts/framework-smoke.mjs python` with each engine | Telegraf 4.16.3, grammY 1.35.0, aiogram 3.34.0 and python-telegram-bot 22.4 fixture suites passed |
| `node compatibility/node/polling.mjs telegraf`, `node compatibility/node/polling.mjs grammy`, `node compatibility/node/multi-bot.mjs` | Native polling and simultaneous multi-bot handlers passed |
| `python compatibility/python/polling.py aiogram`, `python compatibility/python/polling.py ptb` | Native Python polling and rate-limit handlers passed |
| `node compatibility/mcp/fixture.mjs` with each engine and matching MCP command | Official MCP client interoperability passed |
| `node compatibility/browser/mini-app.mjs` and `node compatibility/browser/studio.mjs` with each engine | Chromium automation passed, including group/channel, private keyboard, Business/Stars and scenario controls |
| `node --test site/tests/*.test.mjs` | 41/41, no skips |
| `node scripts/check-agents.mjs` and `git diff --check` | Passed |

Framework fixtures cover polling and acknowledgement, callback and keyboard interactions, media, group moderation and channels, synthetic Stars checkout/refund/subscription, and Business messaging where supported. The shared tests include local webhook delivery, authorization, fault injection, snapshots and JSON boundaries. Node/Python parity compares emulators with each other. The reference for Telegram semantics was the official [Bot API](https://core.telegram.org/bots/api) and its [URL entity description](https://core.telegram.org/constructor/messageEntityUrl).

## Remaining compatibility gaps

- The implemented method inventory contains 47 methods. It is a bounded subset of the live Telegram Bot API.
- The current automatic text entity detector covers explicit HTTP(S) URLs and the existing command syntax. Full Telegram entity detection (bare domains, mentions, hashtags, email and additional entity kinds) remains unimplemented. Explicit `entities`, HTML/MarkdownV2 `parse_mode` and caption entity parsing also remain unsupported in the current text/media paths.
- Business connections and four rights are covered. The full current rights model and outbound Business message editing remain unimplemented.
- Forum topics, reactions, polls, inline queries, contacts, location, forwards, join requests and additional methods are outside the current inventory. No live Telegram account, production server, full official method conformance, or hosted OS matrix was exercised.
- Independent QA reviewed both engine implementations and ran the shared suites. Changes are local and uncommitted. Next publishing requires separate owner authorization.
