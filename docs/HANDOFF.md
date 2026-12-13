# TG Sandbox — canonical handoff

Updated 2026-12-13. **Continue on integration/relay-release**, not main or the divergent design/feature branches. Read this file first, then AGENTS.md, STATUS.md, RELEASE-CHECKLIST.md and the active plan. Inspect branch, HEAD, working tree and actual CI before any change. Do not recreate completed functionality. Keep this short file current at every handoff, with evidence and next action; historical detail belongs in STATUS.md and docs/plans/.

## Baselines
- Runtime/SDK source of truth: e8cf1ee45ec03c81d9f3b36b1c9eb6ec4639e2c7 (PR #1). Complete Go implementation under internal/runtime, cmd/sandbox, native Node/Python SDK, SQLite, Studio, Business, Mini Apps, Stars, MCP, scenarios, snapshots, fault injection. Preserve all existing tests and dependency locks. Last fully green baseline: 5bac909a64f1dc6fa191d9a82cd70c483ac6b11b (8 workflows); native notice bundle e8cf1ee was awaiting CI at handoff.
- Owner's public design: 88a13286d1a97bc659ee2b4de182afa3abf01581 (PR #3). Relay Gate, scroll-driven GPU/Canvas story, reduced-motion fallback, documentation portal. Preserve visual design and interaction. The branch diverged from main and duplicated a minimal runtime; do NOT import its cmd/sandbox, internal/sandbox, go.mod or runtime workflow.
- Legal PR #2: 80026c7fd5764576534cdbd643b591c39cca5c4c; proposed Apache-2.0 and original-brand policy, open/unmerged. Do not silently merge or publish.
- Original branches and main retained. Integration branch is the single workstream; no production deployment or package publication authorized.

## Current stage
Integration of owner's Relay site with existing verified runtime and release gates. Active plan: docs/plans/2026-12-13-relay-integration.md.
1. Selectively transfer visual assets/docs portal and tests; preserve runtime implementation, lockfiles, all eight workflows, SEO/LLM output and preflight.
2. Reconcile obsolete planned-only copy against verified native CI; illustrative website interactions remain clearly labeled, no live API calls.
3. Reconcile CSP with allowlisted local module animation; retain no external connections, no inline executable code, no JS requirement for content; verify browser motion, fallback and docs.
4. Verify all eight workflows at integrated HEAD; record exact runs and regressions. Review native notice packaging and legal gates. Then RC1 candidate, not a published release.

## Do not restart
No new runtime, alternative SDK, alternate architecture, redesign, new branding, replacement of existing security gates, or unrelated dependency upgrade. Never overwrite another agent's work. If on another branch, inspect this integration branch and port only the scoped changes; stop before duplicate implementation. Update this handoff and checklist with verified commit and CI IDs before ending work.
