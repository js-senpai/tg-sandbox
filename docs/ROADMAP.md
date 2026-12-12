# Delivery roadmap

All runtime milestones are planned. Estimates intentionally omitted until P0 validates complexity. Team Lead owns sequencing; QA independently verifies each exit criterion.

| ID | Work | Exit gate |
| --- | --- | --- |
| F0 | Project foundation, agent configs, English brand/site/docs | Repo checks, static build, accessible HTML, explicit pre-alpha status |
| M0 | Go vertical slice + SDK launch + packaging spike | Same binary used by Telegraf, grammY, aiogram and PTB; clean npm/PyPI install on target hosts; command roundtrip |
| M1 | Bot API core, queues, webhooks, validation, SQLite and files | Contract fixtures, race tests, offsets/retry, failure injection and no external egress |
| M2 | Studio, account manager, virtual BotFather, early Business slice | Keyboard/chat interaction and Business enable/connect/disconnect tested end-to-end; access denied where appropriate |
| M3 | SDK adapters, MCP, scenarios, CI isolation | Native frameworks pass versioned matrix; scenario replay deterministic; agent can test without screenshots; artifacts install offline |
| M4 | Extended groups, channels, business rights and virtual clock | Permissions and 24-hour-window boundary tests; feature registry updated |
| M5 | Mini Apps, Stars and payment simulator | Signed test data, bridge contract tests, invoice state machine, no real payments |
| M6 | API expansion, docs, packaging stabilization and release | QA signoff, compatibility matrix, security review, upgrade/rollback, legal and brand compliance gate; human authorization for publish |
| R1 | MTProto feasibility research | Written cost/benefit and isolated spike; does not block Bot API |

## First executable tasks after foundation
1. Pin Go toolchain and create cmd/sandbox plus test package. Test GET /health and POST /bot{token}/getMe for known and unknown synthetic tokens. Expect proper Telegram envelope and rejection. Run go test ./... and go test -race ./... once initialized.
2. Add private chat state and update queue; test that simulated user /start yields one message update, acknowledged offsets do not replay, two environments do not leak.
3. Add sendMessage and verify bot reply persists and appears in a control API history query; test invalid chat and blocked bot.
4. Create Python/Node fixture bots with pinned dependencies; run actual polling against server. Capture test logs and exact versions, not mock-only evidence.
5. Build platform artifacts and wrappers; test start/attach/stop, health handshake, install and teardown on Linux/macOS/Windows. Introduce native CI matrix. Do not claim broad support until verified.
6. Add Studio chat and API inspector, then Business state transition vertical slice. Add Playwright flow and independent QA before MVP claims.

For every milestone create an execution plan with exact signatures and red/green commands when implementation begins. Preserve ADRs and status. No package publication before package names, third-party license review and release approval. The repository license is Apache-2.0.


## Mandatory legal and brand gate (all milestones)

- Enforce [brand and trademark policy](TRADEMARKS.md) from foundation through release; no official third-party logos, icons or confusingly similar copies in any surface or distributable.
- For Studio and Mini Apps, use original or licensed generic icons, a distinct messenger layout and fictional avatars. Blue styling is permitted.
- Before each public release, QA and Team Lead inspect source assets, rendered screens, docs, site, social previews, examples and package artifacts; record evidence and fix all prohibited assets.
- Audit dependency and asset licenses, retain required notices, include Apache-2.0 license in distributions, confirm accurate package metadata and independence disclaimers. Obtain owner approval of name/logo before release; no trademark clearance is implied.
