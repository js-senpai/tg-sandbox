# Release checklist — current gates only

Updated 2026-12-13. Canonical branch: integration/relay-release. The internal technical RC1 is frozen at e2744cf00a6ccd2db6ce5d6fce244ae8dafbfbc7; later license/packaging changes are not part of that frozen candidate.

## Completed technical work

- [x] Functional runtime, SDKs, supported framework integrations, MCP, Studio, scenarios/snapshots, Business, Mini Apps and Stars. See [compatibility](COMPATIBILITY.md) and [status history](STATUS.md); no full Telegram parity claim.
- [x] Relay landing and Studio alignment, original mark, browser functional and responsive checks. No independent accessibility certification.
- [x] Frozen technical RC1: nine successful CI categories, exact archive and installed binary integrity, offline installation on Linux x64/macOS ARM64/Windows x64, release notes. See [candidate record](RC1-CANDIDATE.md).
- [x] Eleven scoped local Linux installed-artifact acceptance checks passed; no independent QA. Historical Linux schema migration and backup rollback verified, not a general downgrade guarantee.
- [x] Apache-2.0 project license and original-brand policy integrated from PR #2 in c96b789. Third-party obligations remain distinct. Existing notice checks retained.
- [x] New Linux packaging license/archive/installation checks passed (49151068183, job 151197828381). SDK manifest-only upload verified; no new Linux native archive retained.
- [x] Reviewed upload configuration of all nine current integration workflow files: no configured native archive upload. Earlier artifacts and workflows on other branches unchanged.

## Remaining actions

- [ ] Confirm macOS/Windows packaging checks and manifest-only outputs, then the nine workflow categories for the selected final source/packaging candidate. Do not rebuild or rerun green checks without a relevant change.
- [ ] Resolve actual applicable modernc generated-code redistribution obligations before distributing affected native binaries. Existing evidence is sufficient to identify the issue, not to grant clearance. Preserve notices. See [exact source review](plans/2026-12-13-exact-generated-source-review.md). Do not repeat completed provenance investigations or silently switch dependencies.
- [ ] Independent/owner acceptance review if available; explicitly record remaining review limitations. Do not present CI or self-acceptance as independent review.
- [ ] Owner decision on release scope and explicit approval before any publication, npm/PyPI release, GitHub tag/release, production deployment or main merge. Source-only release preparation can be considered separately from native binary distribution; no release action has been authorized.

## Scope and evidence

Owner-directed simplification (2026-12-13): no speculative legal work, mandatory paid consultation, trademark registration, external certification or repeated source/header/DWARF/inventory audits. No license obligation is waived. Public native distribution remains blocked pending concrete resolution; project license integration is not clearance for dependencies. Keep only these active gates; detailed historical checks are preserved in [STATUS.md](STATUS.md), [HANDOFF.md](HANDOFF.md), [LICENSE-REVIEW.md](LICENSE-REVIEW.md), [RC1-CANDIDATE.md](RC1-CANDIDATE.md) and the previous checklist in Git (49e3cb7). No new features or redesign without owner direction.

Latest evidence: Packaging verification at c96b789: Linux job 151197828381 in run 49151068183 completed successfully. Actual job log confirms exact project license and scoped metadata in all three archives, existing native executable/notice hashes and offline npm/wheel installed smoke. Actual retained outputs: sdk-manifest-ubuntu-latest 16691810983 (1690 bytes) and linked-license-review-ubuntu-latest 16691821037 (53813 bytes); no SDK binary artifact. macOS queued and Windows in progress at inspection, not yet passed. Inspected all nine workflow YAML files at 49e3cb7: only packaging and browser workflows upload artifacts; configured upload paths are SDK manifest, existing license-review reports and PNG screenshots, not native archives. Historical artifacts and old workflow branches unchanged. At 4c867f0 all nine workflow categories passed (foundation 49150675380, runtime 49150675350, SDK 49150675320, frameworks 49150675353, MCP 49150675404, browser 49150675394, advisory 49150675290, packaging 49150675407, upgrade 49150675354). This is prior technical evidence, not a pass for all new packaging checks. No runtime or design changes, no new provenance research, no independent QA or publication.
