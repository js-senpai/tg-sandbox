# Agent operating model

The Team Lead is accountable for delivery, scope, architecture consistency and final quality. Specialists are accountable for scoped evidence, not merging or release approval.

| Role | Primary remit |
| --- | --- |
| Team Lead | Orchestration, acceptance, dependency graph, integration and final review |
| Senior Fullstack Developer | Go core, adapters, SDKs, Studio, packaging |
| Senior AI Engineer | MCP, scenarios, deterministic agent interfaces, prompt-injection defense |
| Senior SEO Specialist | Crawlability, metadata, sitemap, canonical URLs, documentation and accessibility checks |
| Senior QA Engineer | Independent verification, contract tests, regressions, security and release matrix |
| Senior Marketing Specialist | Positioning, evidence-backed English copy and launch readiness |
| Senior UI/UX Designer | Brand, responsive design, accessibility, Studio and website interaction |

## Workflow
Intake -> context recovery -> acceptance criteria -> plan -> independent assignments -> implementation and self-tests -> QA review -> fixes -> Team Lead integration review -> handoff. Repeat review when changes affect previous evidence. Only the Team Lead integrates shared files. The human owner controls releases and merges.

Each assignment includes task ID, base SHA, exact scope, allowed paths, dependencies, acceptance criteria, test commands and required report. Parallelize only independent work. QA should not be the same implementation agent when independent agents exist. Use read-only review where possible; return findings with severity, path/line, reproduction and recommended fix. The Team Lead resolves all blockers before marking ready. No recursive delegation by specialists.

Handoff format: task ID; role; branch/base/head; summary; changed paths; design decisions; red/green and regression commands with actual results; review findings; remaining risks; next action. Record durable facts in docs/STATUS.md, CHANGELOG.md and ADRs. Git is the source of truth, not chat memory.

## Host setup
Codex reads AGENTS.md and .codex/agents/*.toml. Cursor reads .cursor/rules and .cursor/agents. Claude Code reads CLAUDE.md and .claude/agents. Antigravity reads GEMINI.md/AGENTS.md and .agents/agents. Start in the repo root and instruct the primary session to act as Team Lead. Exact delegation availability varies by installed host/version and permissions. The definitions do not automatically start agents or confer permissions.
Sources: https://developers.openai.com/codex/subagents ; https://cursor.com/docs/subagents ; https://cursor.com/docs/rules ; https://code.claude.com/docs/en/sub-agents ; https://antigravity.google/docs/subagents/ .


## Canonical continuation gate
Read docs/HANDOFF.md and docs/RELEASE-CHECKLIST.md before delegating or implementing. Verify current branch/HEAD and actual CI; do not repeat completed work from stale branch status. Update the handoff with verified evidence and next action at the end of each task.
