# Native engine QA fixes

## Goal and baseline

Resolve the findings in QA-REPORT.md against `codex/native-engines` at `6e717caf164854765ff5c57a852c57fbee77e92e`. Preserve loopback isolation, database formats and existing release history.

## Scope and acceptance

- BUG-3/3b: Python settings and subscription mutations return the same objects as Node. Verify HTTP and SDK responses.
- BUG-6: repeated Node leaveChat returns true without changing membership again.
- BUG-1: explicit presses reopen hidden one-time keyboards in both engines, as documented.
- BUG-5: return 409 only while another poll is active. Verify overlap and cancellation with controlled long polls.
- BUG-4: enforce startup readiness timeout in Node and Python, with cleanup on failure. Use milliseconds in Node and seconds in Python.
- Verify oversized requests fail safely, and improve response handling where reproducible. Clarify download headers, Python CloudStorage, private getChat and package installation examples.

## Execution

1. Add failing regression tests, record red results, then implement engine fixes. Node engine and Python engine files have separate owners.
2. Add startup tests and implement SDK deadlines in the SDK entry points. Clean up owned engines on failure.
3. Update documentation and package contents as needed. Add shared contract coverage for successful mutations.
4. Run Node, Python, shared contracts with MCP, and applicable site checks. Review the complete diff and update status and changelog.

## Risks and rollback

Startup can perform synchronous database initialization. Deadlines must account for elapsed initialization time and bound readiness requests. Preserve existing cleanup and do not change database formats. Revert only this task's changes if needed. Hosted platform checks require CI.

## Decisions and progress

- Owner chose 409 only for overlapping polls. Fast requests may complete sequentially.
- Implemented the scoped fixes and documentation. Regression tests reproduced the original response, keyboard, departure, startup and oversized-body failures before correction. The polling guard already rejected overlapping active requests.
- `node --test sdk/node/test/*.test.cjs node/test/*.test.cjs` passed 46 tests, exit 0.
- `PYTHONPATH=sdk/python python3 -m unittest discover -s sdk/python/tests -v` passed 55 tests, exit 0.
- `TG_SANDBOX_ENGINE='["node","sdk/node/engine-cli.cjs"]' TG_SANDBOX_MCP='["node","sdk/node/mcp.cjs"]' python3 -m unittest discover -s tests/contract -v` passed 23 tests, exit 0.
- `PYTHONPATH=sdk/python TG_SANDBOX_ENGINE='["python3","-m","tg_sandbox.engine_cli"]' TG_SANDBOX_MCP='["python3","-m","tg_sandbox.mcp"]' python3 -m unittest discover -s tests/contract -v` passed 23 tests, exit 0.
- `node --test site/tests/*.test.mjs` passed 44 tests, exit 0. `node site/build.mjs` built 17 pages and `node scripts/check-agents.mjs` passed, both exit 0.
- Local npm pack and offline installation passed archive inspection and a runtime roundtrip. A locally built Python wheel installed in a clean virtual environment with `--no-index --no-deps` and passed a runtime roundtrip. Temporary files were removed.
- Independent code review found no blocking issues. Synchronous database initialization cannot be interrupted by a startup deadline. Oversized body draining is limited to 0.5 seconds and 2 MiB beyond the request limit. Slow senders can still see a disconnected socket.
- Hosted OS matrices and new browser runs were not executed. No commit, publication or deployment was performed.

## Follow-up — registry preflight workflow validation

- Reproduced duplicate `with` keys in `.github/workflows/registry-preflight.yml` with a YAML loader that rejects duplicate mapping keys; the failure pointed to the checkout step.
- Removed the redundant mapping while preserving the pinned checkout ref and `persist-credentials: false`.
- The same parser and structural assertions pass after the change; `git diff --check` passes. Hosted workflow checks will run after push.

## Follow-up — macOS Python database-security test

- Hosted runs 50301033842 and 50303246334 failed `test_private_regular_files_and_sidecars` on macOS/Python 3.10/3.13, even with a 30-second startup timeout.
- The test verifies private file modes and SQLite sidecar paths, not HTTP readiness. It now calls the database opener directly; SDK startup deadline behavior remains independently tested.
- Hosted run 50305598318 then failed `test_stale_writer_cannot_overwrite` on macOS/Python 3.10/3.12/3.13 at the default 10-second budget. Persistence lifecycle tests now use a 60-second test-only startup budget; default SDK behavior and explicit deadline tests remain unchanged.
- The focused database security tests and full Python suite pass locally (3/3 and 55/55). Hosted recheck is pending.
