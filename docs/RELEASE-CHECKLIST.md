# Release checklist

Status: technical RC1 preparation; unpublished development only, no publication authorized. Checked items describe verified prior baselines, not certification.

Owner scope decision (2026-12-13): keep one proportionate license/brand checklist. Preserve existing license evidence, notice bundle and CI checks; do not repeat completed source/header, marker, DWARF, inventory or archive investigations or build new audit tooling without a concrete new finding or relevant dependency/artifact change. No mandatory paid consultation, external certification, trademark registration or speculative legal work. Technical RC1 work may proceed using unpublished development artifacts. Public redistribution remains gated on actual applicable obligations for the pinned modernc code, required notices/source or other conditions, reconciliation of the project license and explicit publication approval. Unresolved obligations are not waived or deemed cleared.

- [x] One Go runtime, native Node/Python SDK lifecycle, framework fixtures, SQLite, Studio, Business, Mini Apps, Stars, MCP, scenarios/snapshots and faults — evidence in STATUS.md.
- [x] Eight workflows green on 5bac909a64f1dc6fa191d9a82cd70c483ac6b11b.
- [x] Audited fixture locks and locked regression passed at ebcc77f; Python Linux 3.12 version pins only, not wheel hashes.
- [x] Owner Relay design and docs portal source identified at 88a1328; isolated design branch evidence in its STATUS history.
- [x] Development native notice bundle verified on all three hosts at 70aa3f9 (49125951611); exact archive and offline installed hashes. Wheel spread path corrected.
- [x] Reviewed selected standard-library ancestor candidate bytes from packaging 49126756221; expanded fingerprint gate; local TDD and all three archived inventory staging checks passed (33/33/32 files).
- [x] Expanded notice bundle packaging and offline installed checks passed on all three hosts at 3639a0e (49130258295).
- [x] Selected modernc GNU-marker source provenance investigated; exact bytes later matched at 9e039dd. Applicable obligations are tracked once in the public-distribution checklist below.
- [x] Selective integration committed: 710deb0 + 902c323; diff against dev confirms no changes to runtime outside Studio presentation, cmd, SDKs, Go modules or fixture locks. Integrated regression still pending.
- [x] Foundation static tests and preflight passed 49125464709 and 49125571253; final candidate rerun required. Accurate public compatibility and LLM/SEO output retained.
- [x] Chromium motion, reduced-motion/no-JS, 16 routes x 4 widths and no external requests passed 49125951557; contact sheets inspected (12 public/14 Studio). Independent accessibility/visual review remains open.
- [x] All eight integrated workflows green at 70aa3f9; evidence in HANDOFF.md and STATUS.md. Final candidate regression and independent review remain open.
- [ ] Verify project license reconciliation in new archives: owner-requested Apache-2.0 and brand policy integrated selectively from PR #2 in c96b789; metadata and exact project LICENSE inclusion wired, CI pending. No trademark or third-party redistribution clearance claim.
- [x] All eight workflow categories green at cddab67 (IDs in STATUS.md); selected GNU-marker contexts matched provenance reports, legal review remains open.
- [x] Real historical v1 -> current v2 migration and backup-based rollback passed on Linux at c0a5efa (49131176957), including old binary rejection and preserved upgraded file.
- [x] All nine workflows green at c0a5efa (STATUS.md); final candidate rerun after further changes required.
- [ ] RC1 packaging, smoke and security gate; explicit approval for public npm/PyPI, GitHub release, production Cloudflare deployment or main merge.

- [x] All nine workflows green at fc0e05d (STATUS.md).
- [x] Serialized JSON security regression passed at 340e210 and f451864 (runtime 49139024909; actual test logs inspected).

- [x] Native artifact and installed executable SHA-256 consistency gate passed on all three hosts at f451864 (49139019588).
- [x] All nine workflows green at f451864; [RC1 readiness](RC1-READINESS.md) records exact evidence and remaining blockers.
- [x] Freeze and verify unpublished technical candidate e2744cf: all nine workflows and exact three-platform native archives passed. See [candidate record](RC1-CANDIDATE.md). Independent review and public distribution gates remain open.

- [x] All nine workflows green at ffb61fe; verified three native binaries against build manifests and examined selected-source DWARF records.
- [x] Linked-code evidence collected; preserved in docs/plans/2026-12-13-linked-code-provenance.md. Zero line records are not clearance.

- [x] Retrieve and match complete source bytes for all five previously flagged modernc files; exact source report identifies additional wrapped LGPL notices (not a clearance).
- [x] Nine workflow categories passed on 9e039dd (run IDs in STATUS.md).

## Single remaining public-distribution license gate

- [ ] Retain verified existing notice bundles and automated checks; complete only missing applicable notices/source or other conditions for actual redistributed artifacts. The pinned modernc generated-code obligations remain unresolved (see docs/plans/2026-12-13-exact-generated-source-review.md). Do not treat the existing evidence as clearance. No mandatory repeat audit or new audit tooling; a focused review or separately authorized technical alternative only if necessary to resolve this concrete blocker. Until resolved, do not publicly redistribute affected native artifacts.


- [x] Relay Studio browser regression passed on b3ad395 (49147884805); 14 real desktop/mobile screenshots inspected in contact sheets. Keyboard/mobile follow-up on 86e46bb remains pending its own browser verification.

- [x] Relay Studio keyboard/mobile follow-up and all nine CI categories passed at 41dddb4 (STATUS.md).
- [x] URL/form UTF-8 boundary and no-mutation HTTP integration tests passed on e2744cf (runtime 49148878085).

- [x] Candidate release notes and exact artifact hashes recorded in [RC1-CANDIDATE.md](RC1-CANDIDATE.md); internal RC1 designation, alpha package metadata unchanged.

- [x] Local private acceptance of exact frozen Linux candidate: offline Node/Python install, matching installed executable and notice hashes, 11 scoped checks passed; [evidence](RC1-CANDIDATE.md). Independent QA remains open; no broader platform acceptance claim.

- [ ] Verify manifest-only public CI packaging output and actual archive license checks on three hosts. Existing historical artifacts not deleted. No public native package distribution before the existing gate is resolved.
