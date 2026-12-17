# CodeQL advanced setup migration

Owner approved preparation of explicit CodeQL configuration. Preserve protected main and existing required code scanning thresholds, signatures, PR rules and deployment settings. This migration is not permission to bypass a failing check.

## Observed blocker

PR #5 (previous head 7e771c296d67634fafae10658f8c1fb43fd352be) completed all ten PR workflows, but GitHub refused squash merge with HTTP 405: Code scanning is still expecting 2 results from CodeQL for 42a5a61 or 7e771c2. Default setup run 49866913686 analyzed actions and javascript-typescript only; logs confirm both SARIF uploads completed. Main default setup run 49870269929 analyzed actions, javascript-typescript, go and python successfully. The difference is consistent with two missing language results, not evidence of a discovered vulnerability.

At this inspection PR #6 dcf1fb4f18576eec3a10b584e34fed7e4d1abba4 had 11/11 successful PR workflows, and stacked PR #7 a3992e44f716316a62ad63090fda13d3c9f1f466 had 10/10. This evidence applies to those heads, not future rebases or merge commits.

## Implementation

Add .github/workflows/codeql.yml to PR #5 with a fixed four-language matrix, independent jobs on Ubuntu, no changed-path filters, main push and PR triggers, weekly scan and manual dispatch. Go uses the repository go.mod version and autobuild, matching the successful default scan's build mode. Other languages use none. Keep the prior /language:<language> result categories; pin action refs to resolved v6/v4 release commits. Minimal job permissions, no publishing tokens, no pull_request_target, no registry or site deployment. A new analysis workflow is not verified until all four jobs complete and results are accepted by GitHub.

## Owner-side cutover — required

GitHub default setup overrides advanced workflows and rejects CodeQL uploads while enabled. The repository connector cannot modify or read the code-scanning configuration endpoint. Prepare the explicit workflow in PR #5 first; then owner uses Settings > Code security > CodeQL analysis > Switch to advanced (GitHub UI may label confirmation Disable CodeQL: it disables default setup). Do not remove the CodeQL requirement in branch rules, disable security protection, or commit the generated template directly to main. Use the already prepared PR instead. If GitHub opens a template editor, do not save a duplicate workflow.

After the switch, inspect Actions for this exact PR head. If the workflow was skipped/disabled or an upload was rejected while default setup was enabled, enable/re-run the explicit workflow if available or update the PR branch through normal review to trigger fresh checks. A manual dispatch may not be available until the file reaches the default branch. Do not claim the migration works until all four scans have uploaded successfully and merge protection recognizes them. If it remains blocked, inspect Security > Code scanning > Tool status and the exact rule violation; do not bypass. Restore default setup if abandoning the transition, recording the outcome.

After the PR #5 merge, update PR #6 against main using a reviewed non-force integration strategy, then verify full CI and four CodeQL languages before merging. Retarget stacked PR #7 to updated main after #6 is merged; reconcile its diff and verify fresh checks. Existing permission for the sequential integrations, manual build-only workflow and Pages update is recorded in PR #5. Do not publish registry packages, distribute native binaries, change protection or re-enable automatic deployments. Retain focused third-party compliance checklist.

References: https://docs.github.com/en/code-security/how-tos/find-and-fix-code-vulnerabilities/configure-code-scanning/configuring-advanced-setup-for-code-scanning ; https://docs.github.com/en/code-security/reference/code-scanning/sarif-files/troubleshoot-sarif-uploads/default-setup-enabled ; https://docs.github.com/en/code-security/reference/code-scanning/workflow-configuration-options .
