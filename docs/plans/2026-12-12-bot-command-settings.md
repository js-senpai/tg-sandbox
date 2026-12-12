# Bot command settings — M1 incremental slice

Baseline: e0b38175263d5cb58ce04a414342341ad3d57a5b. Owner priority: functionality first. No visual changes or official third-party assets.

Scope: setMyCommands, getMyCommands, deleteMyCommands for default and all_private_chats scopes, optional two-letter language code; JSON and form/query serialized parameters. Per-bot settings persist through existing snapshots, rollback on failed writes, no cross-bot leakage. Unsupported scopes/fields (including ephemeral commands) explicitly rejected. Shared identity normalization is still pending; this independent settings slice does not replace it. No Studio/SDK changes or claims of complete upstream parity.

Acceptance: empty array for unset list, valid replacement/deletion, per-language and scope isolation, strict validation, token isolation, restart and stale-write rollback. Source: https://core.telegram.org/bots/api#setmycommands.

Order: add HTTP regression tests first, push red commit; implement handlers and storage; run go test -race -v ./..., go vet ./..., go build ./cmd/sandbox and existing CI regression. Update status with actual results only. Rollback by reverting the feature commits; old snapshots omit command settings. No independent agents available in this session.
