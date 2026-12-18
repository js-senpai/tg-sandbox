# TG Sandbox — repository instructions

All project artifacts, code comments, documentation, commits and agent handoffs are in English.

## Start every task
1. Read docs/HANDOFF.md and docs/RELEASE-CHECKLIST.md first; follow the canonical integration branch and do not restart completed tasks. Then read this file, docs/STATUS.md, docs/PRODUCT.md, docs/ARCHITECTURE.md and docs/ROADMAP.md; inspect git status, current branch, HEAD and recent history. Read relevant ADRs and module instructions. Do not treat old plans as implementation evidence.
2. Act as Team Lead unless explicitly assigned a specialist role. Establish acceptance criteria and scope; consult docs/agents/WORKFLOW.md. Use the installed Superpowers planning, TDD, debugging, review and verification workflows where available.
3. Delegate independent tasks with bounded paths and acceptance criteria; use isolated worktrees where supported. Never run competing writes to the same files. If native subagents are unavailable, execute sequentially and explicitly report the lack of independent review.
4. For a nontrivial task, create/update a living execution plan using PLANS.md. Keep decisions, blockers and verification current. Never replace user changes or silently revise product scope.

## Current delivery priority
Functionality first (owner direction 2026-12-12): build and verify core protocol, native SDKs, framework integration, Business and automation before final landing/Studio visual design. Existing UI remains a debugging surface.

## Proportionate release work

Owner scope decision (2026-12-13): keep one proportionate license/brand checklist. Preserve existing license evidence, notice bundle and CI checks; do not repeat completed source/header, marker, DWARF, inventory or archive investigations or build new audit tooling without a concrete new finding or relevant dependency/artifact change. No mandatory paid consultation, external certification, trademark registration or speculative legal work. Technical RC1 work may proceed using unpublished development artifacts. Public redistribution remains gated on actual applicable obligations for the pinned modernc code, required notices/source or other conditions, reconciliation of the project license and explicit publication approval. Unresolved obligations are not waived or deemed cleared.

## Non-negotiable engineering rules
- New Node.js and Python packages own their respective engines under the owner approved migration in ADR 0005. Keep the shared HTTP contract and run the same behavior fixtures against both. Preserve the Go reference until parity acceptance.
- Bot API wire compatibility is distinct from MTProto. No claim of compatibility without versioned, executable integration evidence.
- Default loopback only, synthetic credentials, no production fallback, no external file fetching by default. Separate authenticated control plane; redact tokens and personal data. Explicitly allowlist webhook and Mini App network destinations; defend against SSRF, path traversal, XSS and malicious fixtures.
- Implement behavior test-first: reproduce failure, demonstrate red, implement smallest fix, demonstrate green, run regression suite. Do not weaken tests to obtain green. Never invent results.
- Keep website content in semantic, crawlable English HTML. No fake metrics, testimonials, screenshots, install instructions or supported-version claims. Label mockups and future APIs. Follow docs/TRADEMARKS.md: no official or confusingly similar third-party brand assets.
- Never publish packages, deploy production, spend money, merge protected branches or change credentials without explicit authorization. Do not include secrets.
- Before handoff run applicable checks, inspect the full diff, obtain independent QA/review when available, update status/changelog and ADRs if decisions changed. Report exact commands, exit status, test counts, remaining risks and commit/PR.
- No autonomous recurring work is implied by agent role files. Tool permissions remain controlled by the host.

## Commands currently available
- `node --test site/tests/*.test.mjs` — site tests
- `node site/build.mjs` — static website build
- `node scripts/check-agents.mjs` — role configuration parity
- `node --test sdk/node/test/*.test.cjs node/test/*.test.cjs` — Node engine and SDK
- `PYTHONPATH=sdk/python python -m unittest discover -s sdk/python/tests -v` — Python engine and SDK
- `TG_SANDBOX_ENGINE='["node","sdk/node/engine-cli.cjs"]' python -m unittest discover -s tests/contract -v` — shared contracts. Set TG_SANDBOX_MCP to exercise MCP.
- `go test -race -v ./...` and `go vet ./...` — historical Go reference
- See [native engine development](docs/NATIVE-ENGINES.md) for package, framework and browser verification. Historical Go packaging scripts apply to the matching historical checkout.
