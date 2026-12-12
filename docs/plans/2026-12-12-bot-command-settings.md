# Bot command settings — M1 incremental slice

Baseline: e0b38175263d5cb58ce04a414342341ad3d57a5b. Owner priority: functionality first. No visual changes or official third-party assets.

Scope: setMyCommands, getMyCommands, deleteMyCommands for default and all_private_chats scopes, optional two-letter language code; JSON and form/query serialized parameters. Per-bot settings persist through existing snapshots, rollback on failed writes, no cross-bot leakage. Unsupported scopes/fields (including ephemeral commands) explicitly rejected. Shared identity normalization is still pending; this independent settings slice does not replace it. No Studio/SDK changes or claims of complete upstream parity.

Acceptance: empty array for unset list, valid replacement/deletion, per-language and scope isolation, strict validation, token isolation, restart and stale-write rollback. Source: https://core.telegram.org/bots/api#setmycommands.

Order: add HTTP regression tests first, push red commit; implement handlers and storage; run go test -race -v ./..., go vet ./..., go build ./cmd/sandbox and existing CI regression. Update status with actual results only. Rollback by reverting the feature commits; old snapshots omit command settings. No independent agents available in this session.

Progress: tests committed first at 62ce4ba6e7a2b3190ca479bf15087a66f77682b3. RED CI queued/in progress at observation; implementation added in following commit. GREEN, race/vet/build and independent QA not yet confirmed. No real Telegram calls, UI changes or external logos.
