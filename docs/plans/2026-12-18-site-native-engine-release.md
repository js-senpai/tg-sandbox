# Native engine site status and release

## Baseline and goal

Baseline: `44cb6bd45814b23a207e9d81088c496edc8fb93c` on `codex/native-engines`.

Update the public development guide to state the verified QA status and release gates for the independent Node.js and Python engines. Prepare a release only from the exact artifact and commit that pass the repository's release checklist.

## Acceptance criteria

- Site copy distinguishes the published source RC1 (historical Go runtime) from unpublished Node.js/Python development engines.
- Site copy describes only locally verified QA and clearly states outstanding hosted platform and feature-inventory gates.
- A site test protects those status claims; site tests and static build pass.
- No engine package, version tag, public deployment or release claim is made while mandatory gates remain open.

## Execution

1. Added a regression assertion for the public development-status copy.
2. Updated the native engine development page. `node --test site/tests/*.test.mjs` passed 45 tests and `node site/build.mjs` built 17 pages.
3. Exact-head runs exposed macOS startup timeouts: run 50303246334 in a filesystem-only security test and run 50305598318 in persistent lifecycle tests on Python 3.10/3.12/3.13. The filesystem test now invokes the database opener directly; persistence lifecycle tests use a 60-second test-only budget. The SDK default and explicit deadline tests are unchanged. Focused database-security tests passed 3/3 and the full Python suite passed 55/55 locally. Hosted recheck is required.
4. `node --test sdk/node/test/*.test.cjs node/test/*.test.cjs` passed 46 tests; both Node and Python shared contract suites passed 23 tests.
5. Handoff, status, changelog and release checklist record the site update, authorization and remaining gates.

## Current gates

- Full Go feature-inventory comparison against both native engines: open.
- Hosted Linux/macOS/Windows runtime matrix: open; exact-head macOS Python 3.10/3.12/3.13 failed before the test-only budget change.
- Native package/release workflow verification: open.
- Owner explicitly requested release and site update; that authorization does not waive technical or redistribution gates. No package publication, merge or deployment has occurred.

## Installed archive follow-up

PR #14 head `fc1fa44` had 28 successful engine jobs and one failed macOS installed-wheel smoke (`155208904841`). The wheel installed successfully, but SQLite startup exceeded the SDK default deadline. Give this persistence smoke the same explicit 60-second test budget as the existing persistence suite. The SDK default and dedicated timeout regressions remain unchanged. Recheck the hosted matrix before publication.
