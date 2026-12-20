# Release checklist — current gates only

## 0.3.0

- [x] Prepare both SDK manifests and run local language, shared contract and site suites.
- [x] Merge PR #27 to protected main and verify all hosted checks.
- [x] Run [release-all](https://github.com/js-senpai/tg-sandbox/actions/runs/50674741105) and verify both registry installations.
- [x] Update release evidence after publication.

## Published 0.2.3

- [x] Merge persistent-token fix PR #25 to protected `main` at `f7cdbecef191c664ec3f94f9973d792376ced59a`; four PR and post-merge workflow categories passed.
- [x] Publish both standalone packages via protected-main `release-all` run [50493888273](https://github.com/js-senpai/tg-sandbox/actions/runs/50493888273).
- [x] Verify immutable tags `node-v0.2.3` and `python-v0.2.3` point to the release commit.
- [x] Verify npm and PyPI descriptions and clean installs from both registries in the release workflow.
- [x] Refresh repository website source to 0.2.3. No website deployment requested or performed.

## Published 0.2.2

- [x] Publish both standalone SDKs through protected-main `release-all` at `61a4f028d48f1081ca187d9fd06ba7db0f6ad59a`.
- [x] Verify both builds, shared contracts, installed-package smokes, registry descriptions and public installations in [release run 50457741428](https://github.com/js-senpai/tg-sandbox/actions/runs/50457741428).
- [x] Verify immutable tags `node-v0.2.2` and `python-v0.2.2` point to the release commit.
- [ ] Deploy the site refresh and check the public documentation routes.

## Historical 0.2.1 publication

- [x] Publish Node.js and Python 0.2.1 through the release workflow.
- [x] Verify registry descriptions and clean installations in [release verification](https://github.com/js-senpai/tg-sandbox/actions/runs/50429491145).


## Workflow-driven release

- [x] Publish both packages and verify the registry descriptions and clean installations using `release-all`.
- [ ] Deploy the site refresh and check the public documentation routes.

## Native engine release gates

- [ ] Verify both standalone engines against the shared behavior fixtures and method inventory.
- [x] Verify clean package installation, Studio, MCP, security and persistence locally on macOS ARM64.
- [ ] Verify the hosted Linux and Windows runtime matrices. macOS remains a local verification target.
- [ ] Verify site content and release workflows against the actual packages.
- [x] Owner explicitly requested the release and site update in the current session. This does not close other technical or redistribution gates.

The historical Go release checklist follows.

Updated 2026-12-16. Canonical branch: integration/relay-release. The internal technical RC1 is frozen at e2744cf00a6ccd2db6ce5d6fce244ae8dafbfbc7; later license/packaging changes are not part of that frozen candidate.

## Completed technical work

- [x] Functional runtime, SDKs, supported framework integrations, MCP, Studio, scenarios/snapshots, Business, Mini Apps and Stars. See [compatibility](COMPATIBILITY.md) and [status history](STATUS.md); no full Telegram parity claim.
- [x] Relay landing and Studio alignment, original mark, browser functional and responsive checks. No independent accessibility certification.
- [x] Frozen technical RC1: nine successful CI categories, exact archive and installed binary integrity, offline installation on Linux x64/macOS ARM64/Windows x64, release notes. See [candidate record](RC1-CANDIDATE.md).
- [x] Eleven scoped local Linux installed-artifact acceptance checks passed; no independent QA. Historical Linux schema migration and backup rollback verified, not a general downgrade guarantee.
- [x] Apache-2.0 project license and original-brand policy integrated from PR #2 in c96b789. Third-party obligations remain distinct. Existing notice checks retained.
- [x] New Linux packaging license/archive/installation checks passed (49151068183, job 151197828381). SDK manifest-only upload verified; no new Linux native archive retained.
- [x] Reviewed upload configuration of all nine current integration workflow files: no configured native archive upload. Earlier artifacts and workflows on other branches unchanged.

## Remaining actions

- [x] macOS/Windows packaging license checks and manifest-only outputs passed; all nine workflow categories green at dd57873.
- [x] Source documentation and exact first-test examples verified at d93f82d; all nine CI categories passed. See [source release preparation](SOURCE-RELEASE.md).
- [x] Owner approved source-only scope, v0.1.0-rc.1 and PR #4 merge after CI; automatic Cloudflare deployment disabled and current deployed version preserved.
- [x] All nine CI categories passed for both push and PR at 330eb713. Initial CodeQL default setup on main passed for Actions and JavaScript/TypeScript.
- [x] PR #4 CI and CodeQL passed; protected squash merge verified, tag targets exact merge-result tree.
- [ ] Resolve actual applicable modernc generated-code redistribution obligations before distributing affected native binaries. Existing evidence is sufficient to identify the issue, not to grant clearance. Preserve notices. See [exact source review](plans/2026-12-13-exact-generated-source-review.md). Do not repeat completed provenance investigations or silently switch dependencies.
- [x] Owner acceptance and source release authorization recorded; independent QA unavailable. CI and self-acceptance are not independent review.
- [x] Source-only prerelease v0.1.0-rc.1 published, no attached assets.
- [x] Owner-authorized manual static Pages deployment to https://tg-sandbox.pages.dev; keep automatic deployments disabled.
- [x] Exact released SHA b24f0e640fd1474901c87eba1a615df4637c7b4e: three-platform SDK lifecycle 49866011083 and packaging 49866011167 passed, including macOS jobs 153663293145 and 153663294714. Historical cancellations remain recorded; no independent QA.
- [x] Owner-approved source-wrapper-only RC1: npm and PyPI both published; public exact downloads and clean Linux runtime tests passed (50051336121). No native redistribution clearance.
- [x] Future OIDC workflow exact PR CI (12/12), protected merge 4aa3d2e, and post-merge CI (10/10) passed.
- [ ] Conditional next release: owner configures npm Trusted Publisher immediately before a real approved release, verifies actual stage/approval, then revokes bootstrap token. No dummy release.
- [x] Canonical Pages deployment fb763306-faed-493f-a223-44bcd7604597 verified at PR9 main ece9a09, including live homepage and both SDK installation pages.

## Scope and evidence

Owner-directed simplification (2026-12-13): no speculative legal work, mandatory paid consultation, trademark registration, external certification or repeated source/header/DWARF/inventory audits. No license obligation is waived. Public native distribution remains blocked pending concrete resolution; project license integration is not clearance for dependencies. Keep only these active gates; detailed historical checks are preserved in [STATUS.md](STATUS.md), [HANDOFF.md](HANDOFF.md), [LICENSE-REVIEW.md](LICENSE-REVIEW.md), [RC1-CANDIDATE.md](RC1-CANDIDATE.md) and the previous checklist in Git (49e3cb7). No new features or redesign without owner direction.

Latest evidence: Packaging verification at c96b789: Linux job 151197828381 in run 49151068183 completed successfully. Actual job log confirms exact project license and scoped metadata in all three archives, existing native executable/notice hashes and offline npm/wheel installed smoke. Actual retained outputs: sdk-manifest-ubuntu-latest 16691810983 (1690 bytes) and linked-license-review-ubuntu-latest 16691821037 (53813 bytes); no SDK binary artifact. macOS queued and Windows in progress at inspection, not yet passed. Inspected all nine workflow YAML files at 49e3cb7: only packaging and browser workflows upload artifacts; configured upload paths are SDK manifest, existing license-review reports and PNG screenshots, not native archives. Historical artifacts and old workflow branches unchanged. At 4c867f0 all nine workflow categories passed (foundation 49150675380, runtime 49150675350, SDK 49150675320, frameworks 49150675353, MCP 49150675404, browser 49150675394, advisory 49150675290, packaging 49150675407, upgrade 49150675354). This is prior technical evidence, not a pass for all new packaging checks. No runtime or design changes, no new provenance research, no independent QA or publication.

Latest update (2026-12-16): At dd57873 all nine workflow categories passed: Foundation 49151340491, Runtime 49151340468, SDK 49151340493, Frameworks 49151340551, MCP 49151340599, Browser 49151340532, Advisories 49151340464, Packaging 49151340530, Upgrade 49151340533. Packaging run 49151340530 all three jobs succeeded; retained SDK manifest IDs Linux 16692066752, macOS 16691024309, Windows 16692440265, plus existing license-review reports; no native SDK archives. Earlier c96b789 run 49151068183 job logs explicitly confirm the project license in all three archives and offline npm/Python installation on all hosts. All 350 tracked blobs at dd57873 inspected by path; no tracked vendor, dist, node_modules, native archive or executable-extension path found. This is path inspection, not an exhaustive content/legal audit. Source release preparation only: propose 0.1.0-rc.1 (source tag), keep current alpha package metadata and private flags; registry names not reserved/verified. Updated Node and Python documentation installation pages with concrete local build and first-test steps, clarified troubleshooting and manifest-only CI. One static red/green content predicate passed; rendered site and actual new quickstart CI pending. Prior SDK lifecycle evidence covers source use; not a new manual source build. No dependency/runtime/design change, tag, publication, merge or deployment. Independent QA unavailable. Native redistribution gate remains open.

Final source-preparation verification (2026-12-16): Source-preparation baseline d93f82d67d83af0aec486c51ce166e97c85d054d: all nine CI categories passed on the exact SHA; duplicate runs may still be in progress. Foundation job 153392753289 logs: 39 tests passed, 0 failed, including the new source-installation test. Packaging run 49789390894 completed successfully with exactly three SDK manifest artifacts (Linux 16994702867, macOS 16994152953, Windows 16996295130) plus existing license-review reports, no native SDK archives. Compared complete Git trees of e2744cf and d93f82d: runtime Go/Studio files, Go pins and SDK executable source files unchanged. Current tree 351 tracked blobs, no matching native archive, dependency vendor/build directory or symlink paths (path review only). Executed the two exact documentation first-test scripts locally on Linux x86_64, Node 22.16.0 and Python 3.13.5, in a disposable directory using the retained e2744cf Linux artifact 16690489198. All three archive hashes and executable fc5c36ee2df176ed0e52a4237c03f5c0c4468e5b96ace096c4e5bc93ceb6ae02 matched the frozen manifest; extracted index.cjs, index.mjs and tg_sandbox/__init__.py Git blob hashes matched d93f82d. node first-test.mjs and python first-test.py both exited 0 with /start in the message history. No new local Go build: available compiler 1.23.2 vs required 1.27.5; actual source builds verified by CI. PR #4 draft, mergeable=true at inspection; compare against main 8f97985 reports ahead 262/behind 0. No independent QA, registry name check, tag creation, merge, publication or deployment. Proposed source tag v0.1.0-rc.1 requires explicit owner approval; verify tag availability before creation. The evidence-only follow-up commit is not the tested SHA and must not be described as already CI-green.


## Approved source release execution — 2026-12-16
Owner approved source-only v0.1.0-rc.1 and PR #4 merge after CI, with no native attachments, npm/PyPI or deployment. Cloudflare Worker tg-sandbox automatic build trigger was removed after filter updates were rejected; zero triggers verified and existing deployment 16c9a1eb-f971-4985-95e7-735c9c4edaff retained. Restore the trigger only with separate approval (repository js-senpai/tg-sandbox, main, root /, empty build command, npx wrangler deploy, all paths, cache enabled). At 330eb713 all 18 push and pull-request runs across nine categories succeeded; PR #4 is ready, not draft. GitHub rejected merge-commit method and subsequently rejected squash merge because required Code Scanning results were missing. No protection bypass. Owner enabled CodeQL default setup; initial scan run 49796527600 on main 8f97985 completed successfully for Actions and JavaScript/TypeScript only. Go and Python analysis not yet evidenced; initial main scan does not verify integration PR. Existing PR predates enablement. This documentation-only update records the approved scope and triggers fresh PR analysis under default setup; verify actual new CodeQL and normal CI results before attempting squash merge with exact expected HEAD. The release tag remains proposed and not created. No new runtime or dependencies, no independent QA, no deployment, no package publication. Current connector has no create-release operation; resolve publication access after successful merge. No further owner approval needed for the already authorized source-only release.


## Public source preview and Pages handoff — 2026-12-16
PR #4 squash-merged at b24f0e640fd1474901c87eba1a615df4637c7b4e; exact source tree matches verified PR head d6fb1be, signed commit. Source-only v0.1.0-rc.1 published as a GitHub prerelease, exact merge SHA, zero attached assets. Owner-authorized manual Cloudflare Pages deployment https://tg-sandbox.pages.dev from same SHA (f9a6bd11-82f3-42f1-9eb2-baae92ac2e09); homepage/docs, canonical, robots and 16-URL sitemap checked. Automatic production and preview deployments disabled; Worker unchanged. GitHub About description, homepage and topics verified. Post-merge and tag runs each have seven successful normal workflows and two failed aggregate workflows due to cancelled macOS jobs; Linux and Windows SDK and packaging passed. No macOS cancellation cause confirmed. CodeQL main passed Actions and JavaScript/TypeScript. Prior fully green PR evidence remains distinct. Current work: docs/rc1-public-launch based on merged main (integration/relay-release retained pre-squash history); PR required. Update public copy and pinned quickstarts, preserve design/runtime/tag. No native or registry publication, no further merge or deployment without approval. See registry release plan and checklist. New documentation changes require CI; no independent review available.

## Release closeout — 2026-12-17
PR #10 security-remediated head 07692fbe4ad8045b6a1caddebde7f9f86916f624 passed 12/12 workflows, including CodeQL 50061025960 and build-only OIDC 50061025676 on Linux, Windows and macOS. Protected squash merge succeeded at 4aa3d2e930459d0f1c89cb10f166514808479643; all 10 post-merge push workflows passed (CodeQL 50063726686, packaging 50063728977, SDK lifecycle 50063726609). No security alert dismissal or bypass. The exact published RC1 source commit b24f0e640fd1474901c87eba1a615df4637c7b4e also has successful three-platform SDK lifecycle 49866011083 and packaging 49866011167; macOS jobs 153663293145 and 153663294714 passed. Other historical cancelled runs remain as recorded. Public wrappers verified in 50051336121; Pages production fb763306-faed-493f-a223-44bcd7604597 verified at ece9a09. Routine RC1 technical preparation is complete. Stop creating repeated closeout commits or rerunning completed checks solely to refresh evidence. Remaining conditional gates: npm-side stage-only Trusted Publisher configuration immediately before the next owner-approved release; actual OIDC stage/approval and later bootstrap token revocation; native redistribution clearance only if native binary distribution is requested; independent QA if requested. No new version, native distribution, site redeployment, credential change or feature work authorized. This documentation-only closeout PR still needs its own protected CI before merge; do not recursively create another documentation PR just to record its own merge.
