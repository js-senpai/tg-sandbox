# Changelog

## Unreleased — 2026-12-13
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




