# Persistent bot token restoration

## Goal and scope

Keep each synthetic bot token stable when a SQLite-backed Node or Python sandbox reopens its database. A start without persistence still creates a new world and new credentials. Keep the session control key ephemeral. Cover root and additional bots, and document one-time credential reissue for databases created before token persistence.

## Non-goals

No revoke/rotate API, token exposure through bot listings, schema version change, Go runtime support, package release, merge, or publication.

## Acceptance criteria

- Both SDK persistence tests prove the root token survives restart and continues authenticating to `getMe`.
- Both multi-bot tests prove child bot tokens survive restart and continue authenticating.
- Existing persisted databases without stored credentials still open and receive generated credentials that survive subsequent restarts.
- Runtime regression suites and shared contracts pass on Node and Python.
- Documentation describes persistence and credential behavior accurately; changelog and status record the change.

## Baseline and dependencies

- Baseline: `3e6110267c8340824025ff6c64f931005f17e6d4` (`main`).
- Depends on existing SQLite snapshots and SDK process lifecycle.
- Worktree initially had only untracked `attachments/` from the supplied audit; preserve it.

## File ownership and ordered tasks

1. Add failing root and multi-bot restart assertions in both SDK test suites; run them to observe red.
2. Persist credentials with SQLite state in Node and Python; retain legacy payload compatibility and validate stored credentials.
3. Update SDK, compatibility, engine, changelog, status and prior audit-plan decision records.
4. Run targeted tests, both engine SDK suites and shared contracts; inspect complete diff and `git diff --check`.

## Verification commands

- Node red/green: `node --test sdk/node/test/sdk.test.cjs`
- Python red/green: `PYTHONPATH=sdk/python python -m unittest discover -s sdk/python/tests -p test_sdk.py -v`
- Full Node: `node --test sdk/node/test/*.test.cjs node/test/*.test.cjs`
- Full Python: `PYTHONPATH=sdk/python python -m unittest discover -s sdk/python/tests -v`
- Shared HTTP contracts with each native engine, plus `git diff --check`.

## Risks and rollback

SQLite payloads may be malformed or predate the credential field. Validate before use, support legacy payloads by minting once, and keep tokens scoped to known bot IDs. If checks fail, revert only these runtime, test and documentation changes.

## Decisions and progress

- 2026-12-19: User corrected the earlier QA-plan decision: rotation is appropriate for non-persistent new worlds, while tokens in a resumed persistent world must remain stable. This supersedes the earlier BUG-1 decision in `2026-12-19-qa-audit-fixes.md`.
- RED observed first: both SDK test suites failed on root and additional-bot token rotation after restart.
- Implemented Node and Python persistence, strict token-shape/topology checks and legacy payload handling. Added tests proving old credential-less database payloads mint a token once and retain it on the next restart.
- Targeted Node SDK tests passed 24/24. Python SDK tests passed 26/26 at the focused discovery run. Full Node engine/SDK tests passed 48/48; full Python engine/SDK tests passed 57/57.
- Shared HTTP contracts passed 28 tests on Node and 28 on Python, with two optional MCP tests skipped for each because `TG_SANDBOX_MCP` was not set. An initial Python contract invocation used a noncanonical engine command and failed startup; rerun with the documented `python3 -m tg_sandbox.engine_cli` command passed.
- Independent read-only review found no concrete defects; reviewer did not rerun tests.
- PR #25 squash-merged to `main` at `f7cdbecef191c664ec3f94f9973d792376ced59a`; all four PR and post-merge workflow categories passed.
- Protected-main `release-all` run [50493888273](https://github.com/js-senpai/tg-sandbox/actions/runs/50493888273) succeeded, including both package builds, contracts, publication, registry descriptions and clean installs. Tags `node-v0.2.3` and `python-v0.2.3` point at the merge commit. No site deployment.
