# Changelog

## 0.3.0 — 2026-12-20

- Add formatted message and caption handling, Business edits, message forwarding and copying, location and contact messages, polls, reactions and inline query fixtures.
- Generate plain HTTP(S) URL entities with UTF-16 coordinates in private, group, channel and Business text messages; refresh entities on edits.
- Preserve account-wide Business owner mode when attaching linked users to child bots and recover missing projections in existing databases and snapshots.
- Accept case-insensitive Bot API method names, including multipart media calls, while retaining method validation and per-bot authorization.

## 0.2.3 — 2026-12-19

- Preserve each bot's token across SQLite-backed restarts in the Node and Python engines. Existing databases without stored credentials mint tokens once on first open; non-persistent worlds still receive new tokens on each start.
- Clarify persistence and attachment behavior in SDK and engine documentation.

## 0.2.2 — 2026-12-19

- Preserve Bot API error codes and descriptions in both SDKs, including existing retry metadata.
- Accept `can_pin_messages`, allow private `deleteMessages`, support Business reply parameters, and use group-specific validation errors.
- Omit absent Mini App storage keys from host helper results while keeping the browser CloudStorage facade compatible.
- Clarify persistent credential rotation and Stars cancellation semantics; correct contract-test discovery and update compatibility guidance.

## Unreleased — published SDK documentation

- Update installation guides and release status for npm and PyPI 0.2.1.


## Unreleased — workflow-driven releases

- Add a single GitHub Actions dispatch for creating SDK tags and publishing both packages with trusted publishing.


## Unreleased — registry descriptions and documentation

- Prepare Node.js 0.2.1 with a registry installation guide and verify its packaged README.
- Refresh website and SDK installation guidance for registry releases.
- Remove the unused Python registry README template.


## Unreleased — CI usage

- Remove macOS runners from routine CI, consolidate browser and dependency checks, and cancel superseded runs.
- Run branch changes through pull requests and retain main branch verification.

## Unreleased — standalone engines

- Remove the legacy runtime and its build and release automation. Compare the Node.js and Python engines using the shared fixtures and method inventory.

## Unreleased — native engine QA fixes

- Align Python account and subscription mutation responses with Node.
- Reopen one-time reply keyboards on explicit presses and make repeated Node group departure safe.
- Enforce startup readiness deadlines and return HTTP errors for bounded oversized Python requests.
- Remove the duplicate checkout configuration from the legacy registry preflight workflow.
- Exercise database permission and sidecar checks directly, without starting the HTTP engine in that filesystem-only test; give persistence lifecycle tests a longer test-only startup budget on slow runners.
- Expand shared contract coverage and clarify SDK and package installation guidance.
- Refresh the website's native-engine development status and release gates.

## Unreleased — native engine migration

- Develop standalone Node.js and Python engines with shared HTTP and MCP contracts.
- Prepare separate package workflows and update the website and development guides. Release remains subject to full feature verification.

## Unreleased — 2026-12-17
- Verify both published RC1 source wrappers by public SHA-256, clean Linux installation and runtime smoke; document exact install commands (site CI pending).
- Record successful first PyPI upload and npm staging; prepare read-only registry download verification and align public status (CI pending).
- Prepare owner-authorized protected first source-wrapper registry submission (CI and actual upload pending).
- Document verified source-wrapper candidates and proposed GitHub-only publishing setup on the site, README and maintainer guide; preserve source installation and unpublished status (CI pending).
- Align public site, README, source quickstarts and developer knowledge with published source-only RC1; document registry release gates (verification pending).

## v0.1.0-rc.1 — 2026-12-16
- First public source-only prerelease; signed squash merge b24f0e6, no attached binaries or registry packages. Manual Pages site deployed; automatic deployments disabled.

### Historical implementation and preparation
- Prepare the proposed source-only RC with actionable Node.js/Python local build instructions and explicit native registry distribution limits (2026-12-16; verification pending).
- Integrate the owner-requested Apache-2.0 project license and original-brand policy, include scoped project licensing in development packages and limit public CI SDK uploads to manifests; verification pending.
- Freeze internal technical RC1 source e2744cf with all nine CI categories and three-platform exact artifact checks passing; record release notes and hashes. No version change or publication.
- Reject invalid UTF-8 in decoded Bot API query/form keys and values before mutation; preserve valid Unicode and duplicate-parameter handling (integration CI pending).
- Refine Relay Studio keyboard navigation, skip-link visibility, mobile header and API Inspector keyboard scrolling; align workspace numbering (CI pending).
- Align actual local Studio with the desktop Relay landing's dark visual system and existing identical Relay Gate mark; preserve all seven workspaces and local APIs. Add contrast and browser theme regression checks (CI pending).
- Consolidated license/brand scope per owner direction; completed investigations retained as historical evidence, technical RC1 preparation proceeds unpublished, and unresolved actual redistribution obligations remain a single public-release blocker. No behavior change.
- Verified all eight integrated workflows and added selected standard-library / modernc source provenance evidence collection (new CI pending).
- Fixed integrated documentation code overflow and strict native wheel notice archive path handling (CI pending).
- Integrated owner Relay landing, documentation portal and scroll-driven presentation with full runtime/SDK history in a dedicated branch; retained SEO/preflight and security gates (CI pending).
- Established canonical integration handoff and release checklist to prevent duplicated work across branches.
- Added exact reviewed third-party notice bundles to native development artifacts and archive/install verification (CI pending).
- Adopted exact audited fixture locks, locked advisory CI passed, and added package graph evidence for native license review; no publication or license clearance.
- Added verified audited-lock handoff and linked native module license inventory review artifacts (CI pending).
- Added required unsupported-role permission flags to chat membership responses, corrected BotFullInfo test typing and added audited dependency lock capture (CI pending).
- Updated getMe to the BotFullInfo capability projection and the Go advisory scanner to v1.11.0 after post-upgrade CI failures (verification pending).
- Raised source/build minimum to Go 1.27.5, upgraded Python/MCP compatibility fixture dependencies following advisory failures, and recorded compiler version in package manifests (CI pending).
- Added SQLite private-file/sidecar checks and independent dependency advisory CI (pending verification).
- Hardened bounded HTTP JSON parsing, ambiguous authentication/origin headers and native SDK credential validation (CI pending).
- Added offline Pages build preflight and exact static output validation; baseline responsive tests passed (new CI pending).
- Added production SEO structured data, social metadata, linked plain-text LLM guide and static Pages security headers (CI pending).
- Redesigned English public landing and updated documentation to actual source-only development coverage (CI pending).
- Redesigned Studio around seven navigable responsive workspaces with persistent connection controls (CI pending).
- Refined the original Signal Chamber identity and added shared brand tokens and asset-parity checks (CI pending).
- Added explicit Studio disconnect, session cleanup and canonical route ID checks (CI pending).
- Added Studio virtual Stars workspace with balance, checkout, receipt history, subscription and clock controls (CI pending).
- Added Studio Mini App test console with scoped launch, CloudStorage and sendData fixtures (CI pending).
- Added Studio Business workspace for synthetic owner/connection, rights, chat, customer messages and virtual clock (CI pending).
- Fixed nil reply keyboard map after restoring an empty snapshot; added multi-bot regression coverage (CI pending).
- Added local Studio bot configuration for localized profiles and scoped command menus (CI pending).
- Added metadata-only Bot API journal and scoped Studio request inspector (CI pending).
- Added Studio group/channel management, shared chat attachment and private keyboard controls (CI pending).
- Added Studio multi-bot private chats, user creation/attachment and account settings (CI pending).
- Added Studio scenario builder, snapshot manager and scoped fault controls with a real browser fixture (CI pending).
- Added optional read-only MCP mode and strict protocol/transport checks (CI pending).
- Added scoped MCP tools, credential-free bot creation, official client fixture and host setup templates (CI pending).
- Added source-only local MCP stdio adapter and 12 bounded control tools (CI pending).
- Added finite 429 retry_after simulation, native fault SDK and framework retry scenarios (CI pending).
- Added finite local Bot API 500/503 and delay injection; corrected multi-bot snapshot test setup (CI pending).
- Added portable scenario JSON validation and native SDK import/export (CI pending).
- Extended snapshots to fixed-topology multi-bot environments with atomic shared-state restoration (CI pending).
- Added native snapshot SDK APIs and replay, capacity and stale-writer tests (CI pending).
- Added bounded local named snapshots with single-bot restore and atomic SQLite account rollback (CI pending).
- Added native scenario SDK APIs, typed reports and four real polling scenario fixtures (CI pending).
- Added bounded authenticated scenario runner with exact reply assertions and fail-fast step reports (CI pending).
- Added native framework recurring Stars receipt dispatch and expiry scenarios (CI pending).
- Added matched native subscription helpers, TypeScript fields, renewal edge-case and SDK tests (CI pending).
- Added local recurring Stars link subscriptions, virtual clock renewal, cancellation and renewal refunds (CI pending).
- Wired opt-in trusted browser invoice checkout to virtual Stars and runtime-derived invoice closure; real Chromium regression added (CI pending).
- Added synthetic local invoice links, scoped checkout/status and explicit WebApp invoice callback (CI pending).
- Added matched Stars SDK helpers and native framework payment scenarios (CI pending).
- Added virtual Stars refunds, chronological transaction history and deterministic checkout expiration (CI pending).
- Added virtual single-use Stars invoice, checkout reservation and atomic settlement (CI pending).
- Added optional Playwright Mini App runner and real Chromium regression workflow (CI pending).
- Added local persistent Mini App CloudStorage and browser callbacks (CI pending).
- Added explicit browser WebApp bridge, local service data fixture and native submission helpers (CI pending).
- Added scoped local Mini App launch authorization, device manifests and native SDK helpers (CI pending).
- Added local signed Mini App initialization fixtures (CI pending).
- Added executable native channel scenarios for four pinned frameworks (CI pending).
- Added chat title/description administration, bot departure and scoped channel promotions (CI pending).
- Added shared text channels, posting/editing rights and independent channel post events (CI pending).
- Added native group control helpers, signed history IDs and group SDK types (CI pending).
- Added shared group text edits, independent edited_message filtering and atomic authorized deletion (CI pending).
- Added permanent group moderation, explicit admin rights and shared permission transactions (CI pending).
- Added explicit shared groups, common history and atomic per-bot update fanout (CI pending).
- Added group role transition events, sticky subscriptions and deterministic privacy controls (CI pending).
- Added per-bot group/supergroup fixtures, membership roles, text messaging and chat queries (CI pending).
- Added native album SDK helpers and exact framework multipart/download compatibility corrections (CI pending).
- Added named multipart attachment resolution and atomic photo/document media groups (CI pending).
- Added native Node/Python byte-only media upload and download helpers (CI pending).
- Added bounded PNG/JPEG photos, original PhotoSize, file reuse and media caption editing (CI pending).
- Added bounded local document upload, reuse, download and incoming document fixtures (CI pending).
- Added scoped webhook authorization and configuration helpers to Node and Python SDKs (CI pending).
- Added allowlisted local webhook delivery, secret header, retries, durable acknowledgement and polling exclusion (CI pending).
- Added global Business activation and atomic cross-bot revocation for shared virtual accounts (CI pending).
- Added matching Node/Python Business control SDK helpers and TypeScript declarations (CI pending).
- Added Business text editing, read/delete rights, persisted read flags and incoming edit/delete updates (CI pending).
- Added selected business chats, inbound business_message updates, isolated history, text replies and deterministic 24-hour permission window (CI pending).
- Added experimental Business eligibility, owner switch, connection lifecycle, scoped rights metadata, getBusinessConnection and persisted business_connection update filtering (CI pending).
- Added SQLite schema v2 with relational user identities and memberships, atomic v1 migration and rollback (CI pending).
- Added explicit shared virtual users, global ID allocation, isolated memberships, atomic Premium propagation and Node/Python attach methods (CI pending).
- Reworked Python loopback HTTP transport to avoid forced server-side connection close, retaining no mutation retries and adding wire regression, phase diagnostics and installed-wheel stress (CI pending; intermittent Windows reset root cause unconfirmed).
- Added localized bot names and descriptions, consistent default name in getMe and new messages, and persistent per-bot overrides (CI pending).
- Implemented persistent per-bot command settings for default/private scopes and language-specific lists; regression verification pending.
- Added multi-bot registry, independent bot tokens, scoped Control API and per-bot queues, histories, keyboard/callback state.
- Added persistent bot identities and independent revisions, restart token rotation, scoped Node/Python clients and simultaneous native Node framework polling tests.
- Added private text message replies, editMessageText, editMessageReplyMarkup and deleteMessage with chat ownership, deletion age and rollback checks.
- Added persistent per-chat text reply keyboards, remove/one-time behavior and Node/Python SDK controls.
- Extended native polling fixtures for all four pinned frameworks to exercise the message lifecycle and reply keyboard interaction.
- Added optional SQLite state persistence with atomic writes, revision conflict detection, rollback and SDK restart options.
- Added multiple virtual private users, targeted histories, language/Premium fields, first-contact and block settings; callbacks route to the correct user.
- Added bounded Python read-only transport retries for transient connection resets; no automatic retry of mutations or getUpdates.
- Verified native framework polling lifecycle through both SDKs and callback roundtrips for all four pinned frameworks.
- Added callback-only inline keyboards, authenticated button clicks, callback updates, answer state and SDK methods. Strict unsupported behavior remains explicit.
- Two subsequent Windows wheel installation checks passed; initial transport failure remains documented with unconfirmed cause.
- Added JSON startup handshake and native Node.js/Python SDK lifecycle, control and Bot API methods, and adapters for four framework targets.
- Added native platform packaging spike: npm SDK and runtime tarballs, Python platform wheels, SHA-256 manifest and offline installation smoke. No registry publication.
- Prioritized functionality over final design per owner direction.
- Implemented cancellable long polling, negative offsets, sticky message update filters, command entities, getWebhookInfo and deleteWebhook polling bootstrap.
- Added real pinned framework command-dispatch CI fixtures; all four passed (Telegraf, grammY, aiogram, PTB). Full lifecycle/packaging remains pending.
- Introduced a Telegram-inspired blue brand for the landing page and Studio.
- Added an initial source-only Go runtime: one private chat, getMe, immediate getUpdates, text-only sendMessage, authenticated control endpoints and embedded functional Studio.
- Added runtime HTTP tests and CI; M0 compatibility and packaging gates remain open.
- Initialized repository and project definition.
- Added cross-host agent roles, workflow and execution plan conventions.
- Added English website, draft brand, documentation and deployment guidance.
- No runtime/SDK release yet.





- Expanded fingerprint-gated unpublished native notice bundle with selected standard-library ancestor candidate texts; local red/green and three archived inventory checks completed, new packaging matrix pending. Generated modernc GNU marker context review remains a public-release blocker.

- Verified expanded native notices through three-host archive/install CI; added bounded checksum-verified GNU-license comment context evidence collector (new CI pending; no legal clearance).

- Added two-real-binary database migration and backup-based rollback CI gate; reviewed selected license context artifacts, with modernc redistribution provenance still unresolved (new upgrade workflow pending).

- Verified real historical v1-to-v2 upgrade and backup rollback on Linux; improved bounded lexical classification of generated-source license markers (four local tests passed; CI pending).

- Unified bounded JSON parsing for serialized Bot API parameters in query/form/multipart; isolated red/green test passed, full CI pending.

- Verify native npm/Python artifact and installed binary hashes against local build manifest before smoke; four local tests and previous Linux artifact passed; three-host CI pending.

- Consolidated verified RC1 readiness evidence and corrected stale development/SDK/compatibility/security documentation; public release blockers remain open.

- Record verified ffb61fe CI and three-platform linked-code provenance review; add read-only DWARF inspection helper. No license gate closed.

- Record hash-matched complete generated-source review, header origins and the earlier line-marker limitation; no public distribution clearance.
