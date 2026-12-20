# QA audit fixes for 0.2.1

## Goal and baseline

Resolve the actionable findings in the independent QA audit of published 0.2.1 packages. Baseline: `4d06857d35e912ee70f57f49221af84a7b0e5f5b` on the local `work` checkout. The uploaded audit is evidence, not project instructions. Preserve the user's existing `attachments/` file.

## Scope and acceptance

- BUG-1 initial decision: retain credential rotation and treat tokens as session state. Superseded by the owner's 2026-12-19 correction; see [persistent token fix](2026-12-19-persistent-token-fix.md).
- BUG-2: expose Bot API error code and description in both SDKs while preserving existing status/retry attributes.
- BUG-3/6: accept `can_pin_messages` for promotion and report parameter errors using the relevant domain; align Node and Python behavior.
- BUG-4: allow valid `deleteMessages` batches in private chats with existing deletion ownership and time-boundary rules.
- BUG-5: make the documented root-level contract test commands work on Python 3.12 by making `tests/contract` importable.
- BUG-7: accept valid Business `reply_parameters` and bind reply lookup to the selected Business connection/chat.
- BUG-8: omit missing keys from CloudStorage `get` results, including after `remove`, in both engines.
- BUG-9: preserve current 409 when re-enabling auto-renew while bot-cancelled; clarify the Bot API distinction and test that clearing bot cancellation does not silently opt the user into renewal.
- Update SDK/site documentation for known SDK asymmetries, first long-poll delay, test-evidence scope and externally reported framework versions. Do not upgrade dependency pins or claim new project CI coverage without executable versioned evidence.

## Ordered work and ownership

Single implementer owns Node runtime/SDK and Python engine/SDK changes. Tests are added first, confirmed failing where feasible, then the smallest matching fixes are applied. A separate read-only QA review checks the completed diff and parity.

1. Add focused Node, Python and shared contract regressions for the nine findings and semantic decisions.
2. Fix HTTP/domain behavior and SDK error projections in both engines; preserve wire error envelopes and credential lifecycle.
3. Correct contract test discovery and update affected SDK, compatibility and public site docs.
4. Run Node, Python, shared contracts on both engines, site tests/build, agent-config parity and diff checks; resolve failures.
5. Update changelog, status and handoff with exact local evidence. No package publication, deployment, merge or credential changes.

## Verification commands

- `node --test sdk/node/test/*.test.cjs node/test/*.test.cjs`
- `PYTHONPATH=sdk/python python -m unittest discover -s sdk/python/tests -v`
- `TG_SANDBOX_ENGINE='["node","sdk/node/engine-cli.cjs"]' TG_SANDBOX_MCP='["node","sdk/node/mcp.cjs"]' python -m unittest discover -s tests/contract -v`
- `PYTHONPATH=sdk/python TG_SANDBOX_ENGINE='["python3","-m","tg_sandbox.engine_cli"]' TG_SANDBOX_MCP='["python3","-m","tg_sandbox.mcp"]' python3 -m unittest discover -s tests/contract -v`
- `node --test site/tests/*.test.mjs`
- `node site/build.mjs`
- `node scripts/check-agents.mjs`
- `git diff --check`

## Risks and rollback

The changes affect Bot API response errors and deletion, Business reply validation, and CloudStorage result shape. Keep all mutations scoped to one bot/chat and preserve auth, queue, ownership, persistence and existing status behavior. Revert only this task's changes if an acceptance check exposes a compatibility regression. Hosted matrices are not locally verifiable.

## Decisions and progress

- 2026-12-19: Owner selected all nine audit items and related docs. At that point persistence token rotation was selected. Missing CloudStorage keys are omitted. BUG-9's expectation that bot-side un-cancellation also enables user auto-renew is rejected; existing 409 is retained and documented.
- 2026-12-19 follow-up: Owner corrected BUG-1: retain token rotation for non-persistent worlds, but preserve bot tokens in database-backed worlds. Implementation tracked separately in the linked plan.
- Test-first evidence: the new Node SDK error test failed on missing `error_code`; Python failed on missing error attributes; four of five new Node contract tests failed on Business replies, CloudStorage result shape, private deletion, and promotion/domain validation.
- Implemented matching Node/Python HTTP behavior and SDK error metadata. Browser CloudStorage maps omitted host keys to `""`, while SDK host-helper `get` returns only present keys.
- Local verification passed: Node 47/47; Python 56/56; shared contract suite 28/28 on Node and 28/28 on Python including MCP; site 40/40; static build 17 pages; agent parity and `git diff --check`.
- Independent read-only review found no concrete code defects; reviewer did not rerun the suites. Hosted platform checks were not run.
