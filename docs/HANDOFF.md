# TG Sandbox — canonical handoff

Updated 2026-12-13. **Continue on integration/relay-release**, not main or the divergent design/feature branches. Read this file first, then AGENTS.md, STATUS.md, RELEASE-CHECKLIST.md and the active plan. Inspect branch, HEAD, working tree and actual CI before any change. Do not recreate completed functionality. Keep this short file current at every handoff, with evidence and next action; historical detail belongs in STATUS.md and docs/plans/.

## Baselines
- Runtime/SDK source of truth: e8cf1ee45ec03c81d9f3b36b1c9eb6ec4639e2c7 (PR #1). Complete Go implementation under internal/runtime, cmd/sandbox, native Node/Python SDK, SQLite, Studio, Business, Mini Apps, Stars, MCP, scenarios, snapshots, fault injection. Preserve all existing tests and dependency locks. Last fully green baseline: 5bac909a64f1dc6fa191d9a82cd70c483ac6b11b (8 workflows); native notice bundle e8cf1ee: seven workflows passed; packaging 49121153526 failed on all three hosts at wheel notice count verification. npm archive notice check passed. Investigate actual wheel members; do not weaken hash verification.
- Owner's public design: 88a13286d1a97bc659ee2b4de182afa3abf01581 (PR #3). Relay Gate, scroll-driven GPU/Canvas story, reduced-motion fallback, documentation portal. Preserve visual design and interaction. The branch diverged from main and duplicated a minimal runtime; do NOT import its cmd/sandbox, internal/sandbox, go.mod or runtime workflow.
- Legal PR #2: 80026c7fd5764576534cdbd643b591c39cca5c4c; proposed Apache-2.0 and original-brand policy, open/unmerged. Do not silently merge or publish.
- Original branches and main retained. Integration branch is the single workstream; no production deployment or package publication authorized.

## Current stage — integrated regression recovery

Integration merge 710deb05249b29162b89341a23830f2444ab0159 has both original histories; 902c3237fc6261e9ff17d02729af54969d9c9cda reconciles tests and brand. Diff against e8cf1ee confirms **zero changes** to Go runtime source outside Studio presentation, cmd, SDKs, go.mod/go.sum and fixture locks. Site now has Relay Gate and original scroll modules, 13 docs routes, truthful development capability copy, existing compatibility matrix and LLM/SEO generator, asset allowlist, no-connect CSP and exact local home module. Studio retains verified workspace/layout and uses Relay Gate. No deployment.

Next action in order:
1. 902c323 passed six of eight workflows (Foundation, runtime, SDK, frameworks, MCP, advisory); Chromium 49125464748 failed at /docs/ width 390 (unbounded source quickstart code); packaging 49125464691 failed wheel notice count on all hosts. d25d2b4 repeated packaging failure 49125571313. Added test-first wheel path regression 163ee96 and corrected strict wheel archive verifier to recognize only root or same-distribution .data/purelib or .data/platlib, preserving exact file/hash and installed-file checks. Constrained docs pre overflow. Verify current HEAD CI and actual emitted wheel path; do not claim success before evidence.
2. Fix any remaining CSP/scroll/browser regressions, inspect screenshots and keep Relay design intact. 
3. Finish standard-library/embedded source provenance and project license review, then RC1. No publish, deploy or main merge. Full integrated CI must pass.

## Do not restart
No new runtime, alternative SDK, alternate architecture, redesign, new branding, replacement of existing security gates, or unrelated dependency upgrade. Never overwrite another agent's work. If on another branch, inspect this integration branch and port only the scoped changes; stop before duplicate implementation. Update this handoff and checklist with verified commit and CI IDs before ending work.
