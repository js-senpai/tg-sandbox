# Delivery roadmap

## Native engine migration

The owner approved full feature parity for the first Node.js and Python release, with a new storage format. Follow [the execution plan](plans/2026-12-18-native-engines.md) for the ordered work and acceptance checks. The release history below describes the Go reference.

## Current release snapshot — 2026-12-17

The public source-only v0.1.0-rc.1 provides the implemented, scoped runtime and Bot API, Studio and Business, SDKs, MCP, scenarios, Mini Apps and virtual payment fixtures. See the [compatibility evidence](COMPATIBILITY.md) for precise tested coverage. These features are available in RC1, not merely planned. The initial source-wrapper registry distribution milestone is complete: both public downloads and clean Linux runtime tests passed. Future publisher automation remains open. Native binaries are not distributed. Broader API coverage and independent QA remain open. The milestone notes below are historical development snapshots, not current availability labels.

M0 technical implementation gates are satisfied for the scoped prototype; independent QA remains pending. M1 has started with callback-only inline keyboards and observable callback answers. Opt-in SQLite persistence and multiple virtual private accounts are implemented in the first M1 slices. Private text replies, bot-authored edits, inline markup edits, deletion and per-chat text reply keyboards are implemented and tested. Multi-bot routing with isolated queues and per-bot persistent partitions is implemented. Explicit shared user identities and scoped command/profile settings are implemented; latest verification pending. Fully normalized storage, remaining bot settings, user-authored edit events, files and actual webhook delivery remain planned. Estimates intentionally omitted until P0 validates complexity. Team Lead owns sequencing; QA independently verifies each exit criterion.

| ID | Work | Exit gate |
| --- | --- | --- |
| F0 | Project foundation, agent configs, English brand/site/docs | Repo checks, static build, accessible HTML, explicit pre-alpha status |
| M0 | Go vertical slice + SDK launch + packaging spike | Same binary used by Telegraf, grammY, aiogram and PTB; clean npm/PyPI install on target hosts; command roundtrip |
| M1 | Bot API core, queues, webhooks, validation, SQLite and files | Contract fixtures, race tests, offsets/retry, failure injection and no external egress |
| M2 | Studio, account manager, virtual BotFather, early Business slice | Keyboard/chat interaction and Business enable/connect/disconnect tested end-to-end; access denied where appropriate |
| M3 | SDK adapters, MCP, scenarios, CI isolation | Native frameworks pass versioned matrix; scenario replay deterministic; agent can test without screenshots; artifacts install offline |
| M4 | Extended groups, channels, business rights and virtual clock | Permissions and 24-hour-window boundary tests; feature registry updated |
| M5 | Mini Apps, Stars and payment simulator | Signed test data, bridge contract tests, invoice state machine, no real payments |
| M6 | API expansion, docs, packaging stabilization and release | QA signoff, compatibility matrix, security review, upgrade/rollback; human authorization for publish |
| R1 | MTProto feasibility research | Written cost/benefit and isolated spike; does not block Bot API |

## Delivery policy (owner direction, 2026-12-12)
Functionality first: prioritize runtime behavior, real framework integration, SDKs, Business and test automation before final visual design. Keep the existing Studio only as a debugging surface; avoid landing-page redesign and polish until core functionality is stable. Final design/accessibility review remains a release gate.

## First executable tasks after foundation
1. Pin Go toolchain and create cmd/sandbox plus test package. Test GET /health and POST /bot{token}/getMe for known and unknown synthetic tokens. Expect proper Telegram envelope and rejection. Run go test ./... and go test -race ./... once initialized.
2. Add private chat state and update queue; test that simulated user /start yields one message update, acknowledged offsets do not replay, two environments do not leak.
3. Add sendMessage and verify bot reply persists and appears in a control API history query; test invalid chat and blocked bot.
4. Create Python/Node fixture bots with pinned dependencies; run actual polling against server. Capture test logs and exact versions, not mock-only evidence.
5. Build platform artifacts and wrappers; test start/attach/stop, health handshake, install and teardown on Linux/macOS/Windows. Introduce native CI matrix. Do not claim broad support until verified.
6. Add Studio chat and API inspector, then Business state transition vertical slice. Add Playwright flow and independent QA before MVP claims.

For every milestone create an execution plan with exact signatures and red/green commands when implementation begins. Preserve ADRs and status. No package publication before names/license and release approval.




## Command settings slice
Implemented scoped bot command settings ahead of the shared-identity migration because the settings are independent of user identity. CI verification pending. Shared identities, normalized storage, remaining bot profile settings, Business and webhook delivery remain planned. No final design changes.

## Bot profile slice
Localized names and long/short descriptions implemented independently of shared user identity, pending CI. Next: shared identity migration and bot-specific memberships; then Business and remaining settings. No final design changes.

## Shared identity slice
Explicit linked virtual identities, global allocation and atomic membership updates implemented; CI pending. Full relational normalization remains separate. No visual changes.

## SQLite v2
User identities and bot memberships normalized in SQLite; migration, atomic writes and restart tests added. CI pending. Messages, updates, other entities and queue normalization remain separate. Next: Business connection vertical slice.

## Business connection slice
Added local eligibility, owner switch, connection lifecycle, supported rights metadata and business_connection updates; CI pending. Next: account-global owner settings and selected chats, business messages and 24-hour rights enforcement, SDK helpers. No final design changes.

## Business messaging slice
Added selected private chats, incoming business_message events, isolated history and text replies with can_reply and deterministic 24-hour window enforcement; CI pending. Next: business edit/delete/read, global owner settings and native SDK/framework scenarios.

## Business mutations slice
Text edit/read/delete and incoming fixture change events implemented; CI pending. Next: native Business SDK wrappers and framework evidence, global owner settings, additional rights.

## Business SDK
Native scoped Business control helpers and integration tests implemented, pending CI; framework Business scenarios next.

## Global Business owner switch
Shared identity activation, cross-bot revocation, attach inheritance and migration implemented; CI pending. Next: Webhooks with explicit loopback allowlist, polling exclusion, delivery acknowledgement and failure tests.

## Loopback webhook slice
Local allowlisted delivery, configuration, secret token, retries, queue acknowledgement, polling conflict and restart safety implemented; CI pending. Next: SDK webhook helpers and real framework webhook integration, then files/media.

## Webhook SDK
Matching scoped helpers implemented; CI pending. Real framework HTTP receiver scenarios next, then media/files.

## Document slice
Local document upload/reuse, incoming fixtures, download and snapshot storage implemented; CI pending. Next photo support and native multipart SDK/framework coverage.

## Photo/caption slice
PNG/JPEG photos, scoped reuse/download, incoming fixtures and media caption mutation implemented; CI pending. Next multipart SDK and real framework media evidence, then media groups.

## Native media SDK
Byte-only multipart upload/download helpers implemented; CI pending. Next real framework media coverage and media groups.

## Media groups
Named attachment compatibility and atomic photo/document albums implemented; CI pending. Next: verify all framework media scenarios and add native group helpers/tests, then groups/channels.

## Album SDK
Native album helpers and precise framework multipart/download corrections implemented; CI pending. Next verify framework evidence, then groups/channels.

## Group foundation
Per-bot group/supergroup creation, member role/send permission, text injection, queries, reply and history implemented; CI pending. Next shared groups, membership events, privacy and moderation, then channels. Group media/keyboard support separate.

## Group events/privacy
Role transition updates, sticky subscriptions and explicit privacy controls implemented; CI pending. Next moderation and shared group model, SDK and framework coverage; channels after group architecture.

## Shared groups
Explicit group attachment, shared membership/history and independent update delivery implemented; CI pending. Next moderation rights and methods, group SDK/framework scenarios and channels.

## Group moderation
Permanent text moderation and explicit scoped admin rights implemented; CI pending. Next group message edits/deletion, SDK/framework evidence and channels.

## Group message lifecycle
Shared text edits and authorized atomic deletions implemented; CI pending. Next group SDK/framework evidence and channels.

## Native group SDK
Matched group control helpers and types implemented; CI pending. Next native framework group dispatch/moderation scenarios, then channels.

## Channel foundation
Shared text channels, subscriber/admin distinction, publish/edit/delete rights and channel post events implemented; CI pending. Next verify SDK/framework evidence and extend channel administration, then Mini Apps.

## Chat administration
Chat title/description, leaveChat, explicit change-info rights and channel promotion implemented; CI pending. Next channel native framework evidence, then Mini Apps and payment fixtures.

## Native channel evidence
Added actual channel dispatch and administration scenarios for four pinned frameworks; CI pending. Next Mini App signed launch context and bridge.

## Mini App init data
Authenticated local signed launch context implemented; CI pending. Next native SDK wrappers, explicit local URL allowlist and browser bridge with platform/theme/viewport, then virtual payments.

## Mini App launch manifests
Exact loopback authorization, deterministic device/theme manifests and matching native SDK helpers implemented; CI pending. Next explicit app-side WebApp bridge and event controls, then virtual payments.

## WebApp bridge
App-side ESM, device state, theme and viewport events, buttons and explicit sendData handoff plus scoped runtime service-message fixture implemented; CI pending. Next browser runner with isolated host controls, storage, virtual payments.

## CloudStorage
Persistent local CloudStorage operations and browser callback facade implemented; CI pending. Next isolated browser runner and real browser evidence, then payments. DeviceStorage/SecureStorage deferred.

## Browser runner
Optional Playwright runner, scoped bridge transports, data acknowledgement and real Chromium test workflow implemented; CI pending. Next virtual payment state machine. Studio browser UX and independent security review remain outstanding.

## Virtual Stars checkout
Private invoice, balance, reservation, checkout/rejection/settlement and update filtering implemented; CI pending. Next refunds, expiration, transaction history, native SDK/framework payment evidence and links; subscriptions later.

## Stars refund and expiry
Refund, transaction pagination and persisted virtual checkout clock implemented; CI pending. Next native SDK and framework scenarios, invoice links and Mini App openInvoice; subscriptions later.

## Native payment SDK
Matched native helpers and four real framework Stars scenarios added; CI pending. Next local invoice links, Mini App openInvoice and recurring subscription fixtures.

## Invoice links
Synthetic persistent invoice links, atomic checkout/status, native SDK and explicit WebApp openInvoice host facade implemented; CI pending. Next wire trusted browser runner and actual Chromium payment scenario, then subscriptions.

## Browser invoice checkout
Opt-in trusted browser checkout handler and real Chromium payment regression implemented; CI pending. Next verify browser and full regression gates, then virtual recurring subscription fixtures.

## Recurring Stars
Link subscription, virtual-clock renewal, cancellation, local user re-enable, renewal refunds and persistence implemented; CI pending. Next native SDK helpers and explicit renewal edge-case coverage.

## Native subscription SDK
Matched Node/Python APIs and subscription edge-case tests implemented; CI pending. Next actual pinned-framework recurring payment dispatch and capability evidence, then expanded automation/scenarios.

## Native recurring receipt dispatch
Executable recurring-payment scenarios for all four pinned frameworks added; CI pending. Next verify, then deterministic scenario engine and snapshots.

## Scenario runner v1
Bounded bot-scoped sequential scenario execution and new-reply assertions implemented; CI pending. Next SDK convenience wrappers, real framework scenario execution, snapshot isolation and replay.

## Native scenario SDK
Matched SDK APIs and real framework polling scenario fixtures implemented; CI pending. Next snapshot/restore, with isolation and replay verification.

## Local snapshots v1
Single-bot capture/restore and atomic SQLite rollback implemented; CI pending. Next SDK wrappers, replay verification and multi-bot design.

## Native snapshot SDK and replay
Native SDK methods and replay/capacity/stale-writer tests implemented; CI pending. Next fixed-topology multi-bot snapshots; no cross-process snapshot export yet.

## Fixed-topology multi-bot snapshots
Whole environment capture and atomic restore implemented, CI pending. Topology recreation and cross-process snapshot portability are not supported. Next scenario import/export and fault injection.

## Portable scenario documents
Versioned JSON validation and native import/export implemented; CI pending. Next deterministic local Bot API fault injection and rate-limit simulation.

## Fault injection v1
Bot-scoped temporary HTTP failure and cancellable delay rules implemented; CI pending. Next SDK wrappers, concurrent/native retry verification and rate-limit simulation.

## Finite rate limits
Scripted 429 and native fault controls implemented; CI pending. Time-window algorithm and raw transport failures remain separate. Next MCP tooling after regression checks.

## Local MCP adapter v1
Source-only stdio command and 12 bounded tools implemented; CI pending. Official client interoperability, scoped bot support, packaging and host setup remain to verify.

## MCP multi-bot tools
Scoped tools and official client fixture added; CI pending. Host templates are not compatibility certification. Next verify interoperability and expand Studio functional surfaces.

## MCP hardening
Read-only mode and protocol/transport negative tests implemented; CI pending. Actual host compatibility and independent security review remain open.

## Studio automation controls
Visual step builder, JSON scenario portability, snapshot manager and scoped fault controls implemented in existing Studio; CI pending. Next bot/account/chat management, inspector and final visual system.

## Studio account management
Private chat bot/user selection, create and attach synthetic accounts, Premium/block settings and bot creation implemented. CI pending. Next group/channel management, keyboards and inspector.

## Studio groups and keyboards
Group/channel management and private keyboard interaction implemented, CI pending. Next API inspector and Business/Mini App controls.

## API inspector
Metadata-only bounded request journal and Studio filters implemented; CI pending. No raw payload viewer or outbound delivery tracing. Next profile and advanced feature controls.

## Studio bot configuration
Localized profile and command management implemented; CI pending. Next resolve browser regression before Business/Mini App/Stars controls.

## Studio Business workspace
Business owner/connection/rights, chat, incoming message lifecycle, read history and virtual clock controls implemented; CI pending. Next Mini App and Stars UI after regression verification.

## Studio Mini App test console
Launch configuration, signed fixture data, CloudStorage and sendData controls implemented; CI pending. Actual app execution via existing SDK Chromium runner, not embedded in Studio. Next Stars and Payments UI.

## Studio virtual Stars workspace
Virtual customer balance, checkout, receipts, subscription and payment clock controls implemented; CI pending. Merchant settlement stays with the bot under test. Next regression stabilization and visual system.

## Studio stabilization
Session cleanup, reconnect and canonical route ID guards added. Verify complete Studio/Stars browser checks before final visual system.

## Brand foundation
Refined Signal Chamber mark and shared palette/type/spacing tokens delivered in both surfaces. CI pending. Next Studio layout and accessibility, then landing and verified screenshots.

## Studio workspace redesign
Seven-view responsive workspace shell implemented; full functional/responsive browser regression pending. Next visual polish and actual screenshots, then public landing.

## Public landing
English landing, docs, compatibility and roadmap content refreshed. Static architecture illustration (not a screenshot), seven workspaces, pinned framework evidence and source quickstart. CI and visual review pending. Next SEO/LLM and Pages preparation.

## Public discovery
Canonical production metadata, structured data and LLM text guides implemented; CI pending. Next static Pages preflight and visual/security/release review. No deployment authorized.

## Pages release preflight
Offline static-output checks and deterministic four-mode builds added. Baseline Studio/public responsiveness passed; real deployment and independent review remain gated. Next security and dependency/license review, approved release candidate.

## Security boundary review
HTTP JSON ambiguity and header checks, SDK credential consistency implemented; CI pending. Next persistence filesystem and dependency advisory review; no security certification or release approval implied.

## Storage and dependency security
Private file prechecks and dependency advisory CI added; pending findings, supported compiler upgrade, lockfiles and license/brand review. No release yet.

## Advisory remediation
Updated Go toolchain and vulnerable fixture dependency pins in response to observed advisory findings. Verify all eight workflows, resolve remaining advisories without waivers, then lock dependencies and complete license/brand review.

## Post-upgrade recovery
Python and npm advisory checks passed after dependency upgrades; Go scanner compatibility and native aiogram BotFullInfo decoding required follow-up. Updated scanner and getMe contract; verify all eight workflows before dependency lock and release work.

## Role projection and lock capture
All five dependency advisory jobs passed at cc3801b. Corrected BotFullInfo test typing and newer aiogram role projection requirements. CI captures audited lock candidates; commit reviewed generated locks and switch fixture tests/audits to them after successful checks. Full regression remains open.

## Reproducibility and license inventory
5323883 all eight CI workflows passed. Reviewed exact audited lock candidates; one-time verified read-only transfer pending, then locked CI install. Collect candidate notices for actual linked native modules across packaging hosts, review and bundle approved notices before public distribution. License PR #2 remains unmerged.

## Audited locks and license review
Committed audited dependency locks, locked advisory CI passed 49116195195. Full locked regression pending. Inspected initial three-host linked-module license inventories; root MIT/BSD-3-Clause plus embedded/transitive notices and a GPL testdata candidate require source selection review. Package graph evidence added. Next verify graph and bundle reviewed redistributable notices, owner review of license PR and brand, release candidate.

## Native notice bundle
Selected graph evidence passed across three targets; no testdata selected. Added fingerprint-gated third-party notice staging and archive/install verification for unpublished packages. Final standard library/embedded source review and project license approval remain open.

## Current priority: unified Relay integration
Follow HANDOFF.md and RELEASE-CHECKLIST.md on integration/relay-release. No duplicate implementation; integrate only owner-design surface into the mature runtime. Verify all gates before RC1.

## Canonical continuation
Relay public design and full functional runtime integrated in integration/relay-release (710deb0, 902c323). Read HANDOFF.md and RELEASE-CHECKLIST.md; next verify integration CI, fix pre-existing wheel notices, license/provenance and RC1. Do not restart on stale branches.

## Integrated regression verified
All eight workflows green at 70aa3f9. Native archive/install notices and Relay motion/no-JS browser checks passed. Next selected standard library and generated-source provenance review, additional notice bundle if applicable, owner legal/brand gate and RC1. Do not restart earlier work.


## Owner-directed RC1 scope simplification — 2026-12-13

Owner scope decision (2026-12-13): keep one proportionate license/brand checklist. Preserve existing license evidence, notice bundle and CI checks; do not repeat completed source/header, marker, DWARF, inventory or archive investigations or build new audit tooling without a concrete new finding or relevant dependency/artifact change. No mandatory paid consultation, external certification, trademark registration or speculative legal work. Technical RC1 work may proceed using unpublished development artifacts. Public redistribution remains gated on actual applicable obligations for the pinned modernc code, required notices/source or other conditions, reconciliation of the project license and explicit publication approval. Unresolved obligations are not waived or deemed cleared.

Next: finish technical review and unpublished RC1 verification without another provenance research cycle. See HANDOFF.md and RELEASE-CHECKLIST.md for the single active checklist. Prior roadmap entries are historical.
