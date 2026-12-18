# Architecture

## Native engine migration

The owner approved independent Node.js and Python engines for new packages. [ADR 0005](adr/0005-native-engines.md) records the decision and the parity gate. Each engine serves the versioned local HTTP API and owns its state. The Go implementation remains the reference until the migration is accepted. See the [development guide](NATIVE-ENGINES.md) for startup and checks.

## Go reference architecture

## Decision
Go core as a standalone executable, React + TypeScript + Vite Studio embedded with go:embed; net/http plus Chi if routing warrants it; SQLite with pure-Go modernc.org/sqlite, sqlc and migrations as complexity warrants. TypeScript SDK (ESM/CJS/types) and Python SDK (sync/async httpx) wrap a common Control API. Go MCP SDK exposes bounded control tools; CLI via Cobra if needed. Public site uses dependency-free static HTML generation with Node.js, decoupled from runtime. Cloudflare Pages serves only the marketing site and docs.

Alternatives: Node single executable makes Python distribution/runtime trickier; Python bundling adds platform complexity; Rust is viable but higher initial development cost. Prefer Go for small cross-platform binaries and maintainability; benchmark rather than promise size/speed.

## Interfaces
Bot API: /bot{token}/{method}, /file/bot{token}/{path}, JSON, form-urlencoded and multipart; exact Telegram response envelopes and method errors. Support GET/POST as specified. Control API /sandbox/v1 with authenticated, versioned operations for bots/users/chats/actions, scenarios, logs, snapshots, clock, fault rules and capabilities. WebSocket or SSE streams ordered events to Studio. Health/readiness and protocol version handshake. SDK launch/attach/stop semantics, dynamic loopback port, ownership of child process, graceful cancellation and cleanup. No implicit fallback to api.telegram.org.

## Domain
Environment -> users, bots, chats, memberships, messages, files, update queues, webhook state, business connections, payment ledger and fixtures. Deterministic IDs/time via injectable clock and seed. Transactionally persist state plus updates. Long polling offset semantics, allowed_updates, webhook retry/secret and exclusive delivery modes. Correct UTF-16 entity offsets, file IDs and ownership, chat rights and error cases. Bound memory, logs and upload sizes. Store binary files separately with safe paths. Isolate sessions and tests. Do not execute bot code in the server.

## Packaging
Build Go binary and embedded UI per OS/arch (Linux, macOS, Windows x64/ARM64 where verified), CGO_ENABLED=0, test artifacts on actual supported hosts. npm root package selects platform packages via optionalDependencies/os/cpu; no install-time download or other runtime. PyPI platform-specific wheels include binary and Python wrapper; no external Go/Node requirement. Verify executable permissions, Windows lifecycle and wheel tags, hashes, clean offline install after download, version handshake. Publish only after owner approval. Package names must be checked for ownership/availability. Docker optional.

## Testing
Go unit/race/integration; SDK Vitest/pytest; real framework fixture tests; Playwright Studio; CI matrix; opt-in sanitized upstream contract comparisons. No real tokens in CI. Separate official Bot API schema snapshots, generated types and hand-written behavior. Track unknown methods. Pin versions and record upstream differences.

## Security
Loopback by default, randomized control credentials, strict origin checks/CSRF protection, file traversal and SSRF defense (including redirects/DNS rebinding), local webhook allowlist, Mini App sandbox isolation, masked logs, request limits and no remote telemetry by default. Public site must never access local sandbox without explicit user action and authorization. Test environment is not a production Telegram gateway.

## Planned layout
cmd/sandbox, internal/{botapi,controlapi,domain,storage,updates,webhooks,business,payments,miniapps,simulation,mcp}, apps/studio, sdk/{node,python}, schemas, compatibility, packaging, site, docs. Create modules as needed rather than empty scaffolding.


## M1 storage decision (2026-12-12)

Use a pure-Go SQLite adapter with pinned dependencies and an opt-in local file. A single schema-versioned state snapshot and optimistic revision provide atomic commit of domain state plus queue for the early prototype. This deliberately precedes the normalized users/bots/chats/messages/updates schema. State remains bounded; full snapshot serialization is not a performance target. Mutations are committed under the runtime mutex and rolled back in memory on failure. Single active writer per file; revision check prevents stale overwrite, not multi-process read coherence. Credentials remain outside storage. Multi-user private chat state is separated from Telegram wire objects; multiple bots and per-bot queues require the next domain migration. See ADR 0002.

## Multi-bot routing decision

The first multi-bot slice reuses the existing server as a partition: one root registry routes exact bot tokens and authenticated scoped control paths. Each partition owns its mutex, queue, history, account map and settings. The existing default snapshot is preserved; a separate sandbox_bots table stores additional bot identity, revision and snapshot. This is a transitional partitioned model, not normalized shared users/chats/messages/updates. See ADR 0003. Next migration must model shared user identity separately from bot-specific chat membership and maintain explicit queue boundaries.


## Shared virtual identity transition

New accounts use environment-wide ID allocation (999 non-fixture IDs maximum) and explicit shared identity metadata. Memberships retain local first-contact and block state; Premium is shared across linked partitions. Registry lock followed by ordered partition locks serializes identity mutations; SQLite commits all changed snapshots plus root revision atomically. Root revision is an allocator guard against stale processes. Existing same-ID legacy accounts remain local and are never implicitly merged; fixture 100001 remains local. This is a compatibility bridge, not the final normalized SQL schema. Historical messages remain immutable. Back up stopped databases before downgrade.

## SQLite schema v2

Current user identity and membership storage is relational; snapshot account maps are retained only in memory and in v1 migration input. The composite identity key (scope_bot_id,user_id) distinguishes shared identity (scope 0) from legacy/fixture identities. Memberships store bot_id, user_id, identity scope and local flags with a foreign key. V1 migrates transactionally with partition revision bumps; v2 opens load and validate relational state. Domain/history/update snapshots remain; do not downgrade a migrated file. See ADR 0004.

## Global Business owner switch
Account-wide Business Mode for shared virtual users is projected into each linked partition snapshot. A registry-to-ordered-partition lock acquisition and atomic root-guarded transaction propagate changes; all subscribed queues are preflighted before revocation. Existing divergent flags are reconciled by union on open; no new connections are activated. Per-bot rights, eligibility, selection and histories remain separate. Fixture/legacy-local identities are excluded. No new schema version is required; this remains a transitional projection, not a separate normalized Business table.

## Webhook transport
Per-bot memory-only exact destination authorization and webhook configuration. Only literal http://127.0.0.1:PORT/path with restricted path; no DNS, proxies, redirects or TLS in this slice. One worker per active webhook, ordered queue head delivered without holding partition mutex, bounded timeout and retry; 2xx durable acknowledgement. Storage failure pauses delivery. Reconfiguration while in flight returns 409; shutdown cancels and joins active workers before database close. Queue persists but config and secrets do not, preventing automatic egress after restart. At-least-once delivery, no exactly-once claim.

## Document storage
Bounded immutable document bytes and metadata per partition stored in existing transactional snapshots (base64 in JSON); content hash unique ID, bot-and-name scoped file ID. Atomic history, queue and file mutation, no external file or URL resolution. Safe attachment downloads only. No garbage collection, file expiry or separate blob table in this slice.

## Photo storage
PhotoSize is a typed projection over the same immutable byte store and combined quota. Content is validated before allocation with dimension/pixel bounds and fully decoded; original bytes retained. Photo IDs have a distinct namespace and are scoped by bot/content; file_unique_id derives from content. No thumbnail generation or external network. Caption updates mutate only current ordinary message history.

## Media groups
Shared bounded multipart collector resolves exact opaque attachment names before mutation. Group preparation validates file bytes and item types; under the partition mutex all references, capacity and combined quota are checked before a single snapshot commit. Group IDs derive from bot and first message ID (no new persisted counter), ordinary history and update filters apply. No partial album delivery to queue on a rejected transaction.

## Group foundation
Per-partition VirtualGroup map and monotonic sequence in snapshots; deterministic negative IDs separate basic groups and supergroups and bot partitions. Deep clone membership maps for atomic rollback. Local accounts provide user projections, group membership and send permission are independent of private Started/Blocked. Ordinary message history and queue reused; no cross-bot group sharing yet. Scope explicitly transitional before shared membership and moderation model.

## Group events and privacy
Member transition payloads capture immutable old/new wire role projections with fixture owner actor. Default my_chat_member subscription, opt-in admin-only chat_member, both persisted and applied to polling/webhooks. Group privacy is a persisted per-bot control switch, disabled by default for legacy fixture compatibility. Delivery filter runs before enqueue, not before history insertion; same-chat reply snapshots permit deterministic reply routing. Queue capacity is checked before role mutation; no cross-bot group semantics yet.

## Shared group projection architecture
Existing per-bot maps are replicated on explicit attachment; group ID encodes origin bot/sequence, all participating bot membership entries have a matching projection. Humans must be explicitly shared identities on every linked partition. Registry then ordered partition locks, root revision guard and single SQLite transaction preserve membership and history consistency; startup rejects divergent replicas. Message IDs common across linked histories, copied pre-attachment IDs are scoped by chat (may coincide with other chats). No bot-to-bot updates; per-bot privacy/filter applied to incoming messages. This is a transitional replicated snapshot model, not a normalized global chat table.

## Moderation subset
Admin rights and promotion provenance are persisted in comparable GroupMembership records, group default text permission stored as inverse flag for legacy compatibility. Membership updates include real simulated acting bot for moderation, not fixture owner. Permission checks and all-partition capacity checks run under registry/ordered locks, then one atomic replica transaction. No actual Telegram calls or timed expiry. Existing group history remains intact after bans.

## Group message lifecycle
Shared edit/delete preflight under registry and ordered partition locks, copy-on-write deletion and immutable historical payloads. One root-guarded SQLite transaction updates all linked projections, separate persisted edited_message subscription and per-bot privacy delivery for human edits. Deletion has no update echo; no partial batch commits.

## Channel text projection
Channel chat type shares the high-negative ID namespace with supergroups (unique origin sequence); shared replica locking, history and membership reused. Wire JSON omits value-typed sender for channel posts and includes sender_chat. No author provenance retained in this subset; edit/delete requires explicit rights. Per-bot channel_post/edited_channel_post delivery filters independent of ordinary messages and group privacy; snapshot rollback applies across all linked projections.

## Shared chat metadata
Current title and description are shared replica state, committed under registry/ordered locks with root revision guard. Historical messages and queued updates remain immutable. Leave is a membership transition (not replica deletion), keeping histories consistent and honoring independent subscriptions. New rights use zero-value-compatible snapshot fields; no schema migration.

## Mini App initialization
Read-only control fixture signs a bounded user projection and timestamp with HMAC-SHA256, derived from WebAppData and the selected partition's synthetic token. No persisted session, external network, third-party Telegram signature or arbitrary signing payload. Explicit timestamps permit stale/future validation tests. Browser bridge and allowlisted launch remain separate.

## Mini App launch boundary
Per-bot memory-only exact URL permission reused strict canonical loopback validator; separate from webhooks. Launch signing and permission check share the partition mutex. Device manifest contains no token/control key and is not persisted; runtime does not navigate or fetch. This boundary governs manifest issuance only, not arbitrary application networking. Browser bridge must be explicit and separately tested.

## Explicit WebApp bridge
Browser-only ESM subpath installs in exact manifest URL without replacing a preexisting Telegram namespace; no networking or production fallback. State/event model is local to browser, runtime remains source of signed identity and service-message fixtures. Synchronous host handoff is not delivery acknowledgement. Separate trusted control endpoint injects typed WebAppData into private history/queue in one transaction, no session capability; no persistent allowlist. Do not expose control credentials to app. Browser network isolation and host orchestration are future work.

## Mini App CloudStorage
Per-partition user-key maps persisted in existing snapshots with deep copy and validation after account restoration. Byte and key quotas preflight under partition mutex; read-only operations do not mutate private contact. Browser facade passes operation-only requests to explicit host callback; trusted host binds identity and URL. No external cloud and no automatic browser network access.

## Optional browser orchestration
Node-only Playwright adapter creates disposable context and preloads the same browser bridge source at the exact top-level launch URL. Separate origin from runtime; page receives manifest and narrow operation-only bindings, trusted host holds SDK and fixes scope. One data submission, explicit flush acknowledgement, bounded storage calls. Intercepted HTTP routing uses no-redirect fetch and rejects redirect responses; blocks service workers/WebSockets. Not a security boundary against malicious pages, browser internals or same-origin backend egress. Caller owns browser and must use trusted fixtures in isolated test environment.

## Virtual Stars checkout
Per-bot snapshot holds balances, immutable invoice records, pending checkout IDs, merchant total. Reservation derived from pending invoices; preflight funds, recipient, filter and queue limits under partition mutex; settlement changes balances, invoice state, receipt and update in one checkpoint transaction. No provider integration, real payments or expiry. Existing snapshot fields zero-value compatible; validation after account restoration. Payment messages cannot be edited/deleted in initial subset.

## Payment ledger and time
Immutable successful/refunded service receipts form chronological ledger, validated against invoice records after account restoration. Refund changes record and both balances plus receipt/queue in one checkpoint. Virtual clock persists in existing payment snapshot; explicit advance expires reservations atomically without deleting historical updates. No real-time scheduling. Zero deadline retained for old pending until first advance.

## Invoice link boundary
Nonresolving reserved-domain template identifiers are per-bot and persisted. Link checkout validates balance/contact/filter/capacity before materializing one invoice per user/link and enqueuing reservation in a single transaction. Retry reuses the immutable invoice. Status compares selected user/message/query to current attempt; not proof of payment or authentication. Explicit bridge onInvoice callback accepts synthetic links only. No URL fetch or real payments.

### MCP first slice
Separate source-only Go stdio adapter attaches to existing runtime with private environment configuration and fixed root Control API routes. Implements a narrow 2025-06-18 JSON-RPC tools subset using standard library; official Go MCP SDK integration remains a follow-up, not a compatibility claim. No arbitrary URLs, shell, files, raw Bot API or token retrieval. Bound I/O, disable redirects and proxies. Snapshot operations cover whole fixed-topology environment; other tools target root bot. See MCP.md.

MCP scope extension: optional numeric bot_id is removed from forwarded arguments and converted only into a fixed scoped control route. Bot creation projects public profile fields, never token. Snapshots remain environment-wide. Test-only official TypeScript client subprocess fixture; no new runtime dependencies.
