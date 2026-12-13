# TG Sandbox — canonical handoff

Updated 2026-12-13. **Continue on integration/relay-release**, not main or the divergent design/feature branches. Read this file first, then AGENTS.md, STATUS.md, RELEASE-CHECKLIST.md and the active plan. Inspect branch, HEAD, working tree and actual CI before any change. Do not recreate completed functionality. Keep this short file current at every handoff, with evidence and next action; historical detail belongs in STATUS.md and docs/plans/.

## Baselines
- Runtime/SDK source of truth: e8cf1ee45ec03c81d9f3b36b1c9eb6ec4639e2c7 (PR #1). Complete Go implementation under internal/runtime, cmd/sandbox, native Node/Python SDK, SQLite, Studio, Business, Mini Apps, Stars, MCP, scenarios, snapshots, fault injection. Preserve all existing tests and dependency locks. Last fully green integrated baseline: 70aa3f936da712b06d0fc60551535d56760bce5c (all 8 workflows). Native notice archive/install checks passed on Linux, macOS and Windows after strict wheel spread path correction. Preserve exact file/hash checks.
- Owner's public design: 88a13286d1a97bc659ee2b4de182afa3abf01581 (PR #3). Relay Gate, scroll-driven GPU/Canvas story, reduced-motion fallback, documentation portal. Preserve visual design and interaction. The branch diverged from main and duplicated a minimal runtime; do NOT import its cmd/sandbox, internal/sandbox, go.mod or runtime workflow.
- Legal PR #2: 80026c7fd5764576534cdbd643b591c39cca5c4c; proposed Apache-2.0 and original-brand policy, open/unmerged. Do not silently merge or publish.
- Original branches and main retained. Integration branch is the single workstream; no production deployment or package publication authorized.

## Current stage — license provenance and RC1 gates

Integrated baseline 70aa3f9 is green: Foundation 49125951607, runtime 49125951527, native SDK 49125951562, frameworks 49125951601, MCP 49125951594, advisory 49125951717, packaging 49125951611, Chromium 49125951557. Packaging verified 24/26/23 files (Linux/macOS/Windows, including manifest/readme) in npm and wheel plus offline installed bytes; wheel places the package in its valid .data/purelib location. Browser: 16 routes x 4 widths with JavaScript disabled, local motion and reduced-motion under generated CSP, no external requests. Reviewed contact sheets of 12 public and 14 Studio screenshots (artifacts 16680624936 and 16680764578); no obvious critical clipping in viewed portions, some dim motion transition frames and long mobile scroll. Independent accessibility/visual QA remains open.

Latest fully green baseline bfb1367: all eight workflows succeeded (IDs in STATUS.md). Reviewed selected standard library ancestor notices from packaging 49126756221, artifacts 16681506184 / 16681845474 / 16681656630. Added fingerprint-gated exact candidate bytes to staging, including explicitly conditional boringcrypto notice; local red/green 2 tests and all three archived inventory stage checks succeeded (33/33/32 total files). No public clearance.

Expanded notice bundle verified on Linux, macOS and Windows at 3639a0e (packaging 49130258295; test, archive and offline installed checks all passed). Seven workflow categories green; framework still in progress at observation. Exact source retrieval blocked (GitLab file access and local proxy DNS). New CI collector obtains bounded comment-only context from the same checksum-verified selected modernc source files. Local TDD 2 tests passed; integration CI and actual context review pending. No legal clearance.

Latest fully green baseline cddab67: all eight workflows succeeded (IDs in STATUS.md). Inspected three selected-license-context archives; five source hashes and marker positions matched provenance. GCC Runtime Library Exception and LGPL header leads observed; Windows SQLite and Linux contexts partial. No public clearance. Added ninth workflow for actual historical v1 binary -> current v2 migration and backup-based rollback, pending execution.

Latest fully green baseline c0a5efa: all nine workflows succeeded, including real v1 -> v2 migration and backup-based rollback on Linux (49131176957, verified log). Windows SQLite context still lacks six GNU-marker classifications. Improved collector now reports lexical marker categories (line/block comment, literal, code or unclassified) without exporting literal values or code; local red/green four tests, new CI and actual context review pending.

Latest fully green baseline fc0e05d: all nine workflows passed (IDs in STATUS.md). Three classification artifacts reviewed; all 30 marker positions in five selected files are comments, including six Windows SQLite block comments. Two contexts partial; actual applicable redistribution obligations remain unresolved. Closed the known serialized-JSON parser policy gap in six paths; isolated red/green passed, full integration CI pending.

340e210 CI observed 8/9 workflow categories green (IDs in STATUS.md). Added native artifact/embedded/installed executable hash verification against local build manifest; four local tests and real previous Linux archive verification passed. New three-host CI pending. No signature or clearance claim.

Latest fully green baseline f451864: all nine workflows passed (also 340e210). Verified actual runtime JSON tests, three-host package integrity/install steps, and locked native framework jobs. Consolidated evidence and blockers in docs/RC1-READINESS.md; corrected stale docs, no behavior change. Documentation commit CI pending.

Latest fully green baseline ffb61fe: all nine workflows passed. Three actual native artifacts hash-verified and inspected offline. Four marker-bearing libc files have zero DWARF line records (positive capi controls); Windows SQLite has 196013 records elsewhere, no records near its six markers. This is not proof of absence of protected contributions or legal clearance. Exact reproduction and decisions in docs/plans/2026-12-13-linked-code-provenance.md. New helper/docs CI pending.

7ee1a7b: eight workflow categories passed, SDK lifecycle queued at inspection. All five complete flagged source files retrieved via immutable public SQLite mirror and pinned libc vendor source; bytes and SHA-256 match historical CI inventory. Identified GCC stddef.h/stdarg.h/limits.h, glibc headers and wrapped LGPL notices (43 glibc headings in Linux UUID plus one GCC heading). Earlier 30 single-line marker positions were not exhaustive. Detailed evidence and owner options: docs/plans/2026-12-13-exact-generated-source-review.md. No clearance or new runtime/dependency changes.

Next action in order:
1. Check current HEAD CI; do not repeat completed source retrieval/marker/DWARF reviews. The remaining actual license determination requires qualified independent review of exact contributions and obligations. Present owner the documented options: retain unpublished development, obtain focused review, or approve isolated paired dependency evaluation. Do not invent a release clearance.
2. Owner project-license/brand decision (PR #2 open, original Relay Gate); independent runtime/browser review remains open. No unauthorized main merge, deployment, tag or release.
3. Freeze and verify final candidate only after release gates resolved. Preserve design and current verified runtime; avoid unrelated feature expansion.

## Do not restart
No new runtime, alternative SDK, alternate architecture, redesign, new branding, replacement of existing security gates, or unrelated dependency upgrade. Never overwrite another agent's work. If on another branch, inspect this integration branch and port only the scoped changes; stop before duplicate implementation. Update this handoff and checklist with verified commit and CI IDs before ending work.
