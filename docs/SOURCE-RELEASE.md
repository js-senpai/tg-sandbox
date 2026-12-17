# Source release preparation — proposed 0.1.0-rc.1

Status: published, 2026-12-16. [Source-only v0.1.0-rc.1 prerelease](https://github.com/js-senpai/tg-sandbox/releases/tag/v0.1.0-rc.1), exact tag target b24f0e640fd1474901c87eba1a615df4637c7b4e. Historical preparation below remains evidence, not current status. Keep the original technical candidate e2744cf immutable; dd57873 is the verified post-license baseline. The documentation update requires its own CI verification.

## Scope and version

- Proposed Git tag: `v0.1.0-rc.1`. This is an initial release candidate, not a stable 1.0 promise. Owner approval and tag availability check required before creation.
- Ship the reviewed project source via GitHub's source archive only. No native executable, wheel, npm tarball, dependency vendor tree, runtime database or build output attached to a release.
- Local build: Go 1.27.5 or a newer supported security-patched toolchain, Node.js 22+ or Python 3.10+; see [local development](LOCAL-DEVELOPMENT.md) and [SDK](SDK.md). Dependency acquisition may need internet, bot testing stays local.
- Registry packages remain unpublished, with provisional names and unchanged alpha metadata. No npm/PyPI name availability or ownership claim; no registry credentials or publishing actions needed for a source-only release.
- Preserve Apache-2.0 project license, independent branding and third-party terms. Source-only scope avoids bundling the identified native dependency code; it is not legal clearance. Existing modernc redistribution blocker stays open for native artifacts.

## Proposed GitHub release notes (draft)

TG Sandbox 0.1.0-rc.1 — Source preview

A local-first Telegram Bot API emulator for testing bots without a real Telegram account or production token. Includes a shared Go runtime, source Node.js and Python SDKs, seven-workspace Relay Studio, supported virtual chats, media, Business, Mini Apps, Stars, snapshots, scenarios and local MCP tools. See the documented compatibility matrix for the tested subset and exact framework versions; no MTProto or full Telegram parity claim.

Build from the checked-out source using the documented Go toolchain and run the source SDK examples. No precompiled binaries or registry packages in this preview. Initial dependency download may require internet access. Use synthetic fixtures and private database paths; do not expose the runtime publicly.

## Release execution gates

1. Check the exact selected source commit's nine existing CI categories and review the source documentation diff. Confirm source tree scope and the existing manifest-only packaging output; no new audit framework.
2. Obtain owner acceptance and approval of source-only scope, proposed version and target commit. Independent QA unavailable so far; record this limitation.
3. After explicit approval, verify tag availability, merge the canonical integration PR #4 into main using the approved method, and verify the resulting source SHA before creating the prerelease/tag. Do not merge stale PRs #1–3 wholesale. No native attachments, registry release or production deploy by implication.
4. Separately approve the canonical site origin and deployment; follow [deployment](DEPLOYMENT.md) and verify actual public responses.
5. Native distribution remains separate until the concrete modernc obligations are resolved and registry names/platforms and package versions are approved.

## Verified baseline

At dd57873 all nine workflow categories passed: Foundation 49151340491, Runtime 49151340468, SDK 49151340493, Frameworks 49151340551, MCP 49151340599, Browser 49151340532, Advisories 49151340464, Packaging 49151340530, Upgrade 49151340533. Packaging run 49151340530 all three jobs succeeded; retained SDK manifest IDs Linux 16692066752, macOS 16691024309, Windows 16692440265, plus existing license-review reports; no native SDK archives. Earlier c96b789 run 49151068183 job logs explicitly confirm the project license in all three archives and offline npm/Python installation on all hosts. All 350 tracked blobs at dd57873 inspected by path; no tracked vendor, dist, node_modules, native archive or executable-extension path found. This is path inspection, not an exhaustive content/legal audit. Source release preparation only: propose 0.1.0-rc.1 (source tag), keep current alpha package metadata and private flags; registry names not reserved/verified. Updated Node and Python documentation installation pages with concrete local build and first-test steps, clarified troubleshooting and manifest-only CI. One static red/green content predicate passed; rendered site and actual new quickstart CI pending. Prior SDK lifecycle evidence covers source use; not a new manual source build. No dependency/runtime/design change, tag, publication, merge or deployment. Independent QA unavailable. Native redistribution gate remains open.

No new tooling or source archive publication in this preparation task. Rollback: revert the scoped documentation change before publication; after release, do not rewrite published tags silently.


## Final source-preparation verification — 2026-12-16
Source-preparation baseline d93f82d67d83af0aec486c51ce166e97c85d054d: all nine CI categories passed on the exact SHA; duplicate runs may still be in progress. Foundation job 153392753289 logs: 39 tests passed, 0 failed, including the new source-installation test. Packaging run 49789390894 completed successfully with exactly three SDK manifest artifacts (Linux 16994702867, macOS 16994152953, Windows 16996295130) plus existing license-review reports, no native SDK archives. Compared complete Git trees of e2744cf and d93f82d: runtime Go/Studio files, Go pins and SDK executable source files unchanged. Current tree 351 tracked blobs, no matching native archive, dependency vendor/build directory or symlink paths (path review only). Executed the two exact documentation first-test scripts locally on Linux x86_64, Node 22.16.0 and Python 3.13.5, in a disposable directory using the retained e2744cf Linux artifact 16690489198. All three archive hashes and executable fc5c36ee2df176ed0e52a4237c03f5c0c4468e5b96ace096c4e5bc93ceb6ae02 matched the frozen manifest; extracted index.cjs, index.mjs and tg_sandbox/__init__.py Git blob hashes matched d93f82d. node first-test.mjs and python first-test.py both exited 0 with /start in the message history. No new local Go build: available compiler 1.23.2 vs required 1.27.5; actual source builds verified by CI. PR #4 draft, mergeable=true at inspection; compare against main 8f97985 reports ahead 262/behind 0. No independent QA, registry name check, tag creation, merge, publication or deployment. Proposed source tag v0.1.0-rc.1 requires explicit owner approval; verify tag availability before creation. The evidence-only follow-up commit is not the tested SHA and must not be described as already CI-green.

| Workflow | Successful run |
| --- | --- |
| Foundation checks | [49789390855](https://github.com/js-senpai/tg-sandbox/actions/runs/49789390855) |
| Runtime checks | [49789390820](https://github.com/js-senpai/tg-sandbox/actions/runs/49789390820) |
| Native SDK lifecycle | [49789390911](https://github.com/js-senpai/tg-sandbox/actions/runs/49789390911) |
| Framework compatibility slice | [49789390901](https://github.com/js-senpai/tg-sandbox/actions/runs/49789390901) |
| MCP client interoperability | [49789390807](https://github.com/js-senpai/tg-sandbox/actions/runs/49789390807) |
| Mini App browser checks | [49789390835](https://github.com/js-senpai/tg-sandbox/actions/runs/49789390835) |
| Dependency advisory checks | [49789390816](https://github.com/js-senpai/tg-sandbox/actions/runs/49789390816) |
| SDK packaging spike | [49789390894](https://github.com/js-senpai/tg-sandbox/actions/runs/49789390894) |
| Database upgrade and rollback | [49789390803](https://github.com/js-senpai/tg-sandbox/actions/runs/49789390803) |

No remaining routine implementation task for the proposed source preview. Owner decision: approve source-only scope, version and merge of the reviewed integration PR, or retain draft. After approval verify current HEAD, checks and resulting main tree before tagging. Native binaries, registry publication and production deployment remain separate decisions.


## Approved source release execution — 2026-12-16
Owner approved source-only v0.1.0-rc.1 and PR #4 merge after CI, with no native attachments, npm/PyPI or deployment. Cloudflare Worker tg-sandbox automatic build trigger was removed after filter updates were rejected; zero triggers verified and existing deployment 16c9a1eb-f971-4985-95e7-735c9c4edaff retained. Restore the trigger only with separate approval (repository js-senpai/tg-sandbox, main, root /, empty build command, npx wrangler deploy, all paths, cache enabled). At 330eb713 all 18 push and pull-request runs across nine categories succeeded; PR #4 is ready, not draft. GitHub rejected merge-commit method and subsequently rejected squash merge because required Code Scanning results were missing. No protection bypass. Owner enabled CodeQL default setup; initial scan run 49796527600 on main 8f97985 completed successfully for Actions and JavaScript/TypeScript only. Go and Python analysis not yet evidenced; initial main scan does not verify integration PR. Existing PR predates enablement. This documentation-only update records the approved scope and triggers fresh PR analysis under default setup; verify actual new CodeQL and normal CI results before attempting squash merge with exact expected HEAD. The release tag remains proposed and not created. No new runtime or dependencies, no independent QA, no deployment, no package publication. Current connector has no create-release operation; resolve publication access after successful merge. No further owner approval needed for the already authorized source-only release.


## Public source preview and Pages handoff — 2026-12-16
PR #4 squash-merged at b24f0e640fd1474901c87eba1a615df4637c7b4e; exact source tree matches verified PR head d6fb1be, signed commit. Source-only v0.1.0-rc.1 published as a GitHub prerelease, exact merge SHA, zero attached assets. Owner-authorized manual Cloudflare Pages deployment https://tg-sandbox.pages.dev from same SHA (f9a6bd11-82f3-42f1-9eb2-baae92ac2e09); homepage/docs, canonical, robots and 16-URL sitemap checked. Automatic production and preview deployments disabled; Worker unchanged. GitHub About description, homepage and topics verified. Post-merge and tag runs each have seven successful normal workflows and two failed aggregate workflows due to cancelled macOS jobs; Linux and Windows SDK and packaging passed. No macOS cancellation cause confirmed. CodeQL main passed Actions and JavaScript/TypeScript. Prior fully green PR evidence remains distinct. Current work: docs/rc1-public-launch based on merged main (integration/relay-release retained pre-squash history); PR required. Update public copy and pinned quickstarts, preserve design/runtime/tag. No native or registry publication, no further merge or deployment without approval. See registry release plan and checklist. New documentation changes require CI; no independent review available.
