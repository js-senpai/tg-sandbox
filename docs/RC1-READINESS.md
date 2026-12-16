# RC1 readiness — verified development baseline

**Current technical RC1:** [frozen candidate e2744cf](RC1-CANDIDATE.md), all nine workflows and three-platform artifact checks passed. The earlier baseline evidence below is historical. Public release remains blocked; no independent review or publication authorized.

Updated 2026-12-13. Candidate evidence refers to source commit `f4518647d55ac27f03dee7d82ef1a735d1c41286` on `integration/relay-release`. This is **not a published RC1, legal clearance, security certification or authorization to distribute**. The evidence does not automatically apply to a later commit. The technical regression suite is green; public redistribution remains blocked.

## Verified technical gates

| Workflow | Run | Result |
| --- | --- | --- |
| Foundation checks | [49139024955](https://github.com/js-senpai/tg-sandbox/actions/runs/49139024955) | PASS |
| Runtime checks | [49139024909](https://github.com/js-senpai/tg-sandbox/actions/runs/49139024909) | PASS |
| Native SDK lifecycle | [49139024870](https://github.com/js-senpai/tg-sandbox/actions/runs/49139024870) | PASS |
| Framework compatibility slice | [49139019655](https://github.com/js-senpai/tg-sandbox/actions/runs/49139019655) | PASS |
| MCP client interoperability | [49139025033](https://github.com/js-senpai/tg-sandbox/actions/runs/49139025033) | PASS |
| Mini App browser checks | [49139024877](https://github.com/js-senpai/tg-sandbox/actions/runs/49139024877) | PASS |
| Dependency advisory checks | [49139025119](https://github.com/js-senpai/tg-sandbox/actions/runs/49139025119) | PASS |
| SDK packaging spike | [49139019588](https://github.com/js-senpai/tg-sandbox/actions/runs/49139019588) | PASS |
| Database upgrade and rollback | [49139024857](https://github.com/js-senpai/tg-sandbox/actions/runs/49139024857) | PASS |

Runtime job 151159377578 logs explicitly confirm TestObjectParamBoundary, TestSerializedBotAPIJSONBoundaries and TestMultipartSerializedJSONBoundary passed. Both framework jobs (151159360104, 151159360290) passed locked dependency installation, actual framework smoke and native polling; Node also passed simultaneous multi-bot polling. Tested versions and limits are in [COMPATIBILITY.md](COMPATIBILITY.md).

Packaging jobs 151159359791 (Linux x64), 151159360027 (macOS ARM64), and 151159360059 (Windows x64) passed the package-integrity unit tests, build and offline installed SDK smoke. Archive set, archive bytes, embedded/installed runtime bytes and notice hashes are verified by the test scripts against the local build manifest. This is not a signature or independent supply-chain attestation. Platform tags do not establish wider OS/architecture or manylinux support.

Migration and backup-based rollback was verified using the historical v1 source fixture and current v2 runtime on Linux. It is not an arbitrary-version upgrade/downgrade promise. Browser CI and prior contact-sheet review are evidence for the selected routes/widths and motion cases, not independent accessibility certification.

## Scope decision — 2026-12-13

Owner scope decision (2026-12-13): keep one proportionate license/brand checklist. Preserve existing license evidence, notice bundle and CI checks; do not repeat completed source/header, marker, DWARF, inventory or archive investigations or build new audit tooling without a concrete new finding or relevant dependency/artifact change. No mandatory paid consultation, external certification, trademark registration or speculative legal work. Technical RC1 work may proceed using unpublished development artifacts. Public redistribution remains gated on actual applicable obligations for the pinned modernc code, required notices/source or other conditions, reconciliation of the project license and explicit publication approval. Unresolved obligations are not waived or deemed cleared.

## Public release blockers

| Gate | State | Closure criteria |
| --- | --- | --- |
| Generated modernc dependency provenance and redistribution | Open | Determine applicable obligations for the pinned selected code; include all required notices/source/conditions or choose a separately reviewed technical alternative. Comment classification alone is insufficient. |
| Project license and brand | Owner decision | Review PR #2 and reconcile approved license with source and packaging; confirm original Relay Gate mark/name. No trademark clearance is claimed. |
| Independent review | Open | Independent review of runtime and browser trust boundaries and accessibility, with findings triaged; current CI does not substitute for this review. |
| Final candidate verification | Technical candidate verified | e2744cf, nine passing workflows, exact archive/native hashes and internal release notes in RC1-CANDIDATE.md. Any new code/metadata requires a fresh candidate. |
| Publication and deployment | Not authorized | Explicit owner approval before public npm/PyPI/GitHub release, production deployment or protected-branch merge. |

## Supported scope

One local synthetic Bot API runtime and shared Node/Python SDKs. Use trusted fixture code and private directories, never production Telegram credentials. Compatibility is limited to the documented verified features, versions and transports. MTProto and full Telegram parity are not claimed. See [security](SECURITY.md), [license review](LICENSE-REVIEW.md), [release checklist](RELEASE-CHECKLIST.md) and [handoff](HANDOFF.md).

## Earlier verified JSON-hardening baseline

Commit `340e210898bf977207b30fcde6a8cef9811f12e1` also passed all nine workflow categories.

| Workflow | Run | Result |
| --- | --- | --- |
| Foundation checks | [49138756480](https://github.com/js-senpai/tg-sandbox/actions/runs/49138756480) | PASS |
| Runtime checks | [49138756592](https://github.com/js-senpai/tg-sandbox/actions/runs/49138756592) | PASS |
| Native SDK lifecycle | [49138756505](https://github.com/js-senpai/tg-sandbox/actions/runs/49138756505) | PASS |
| Framework compatibility slice | [49138756530](https://github.com/js-senpai/tg-sandbox/actions/runs/49138756530) | PASS |
| MCP client interoperability | [49138756489](https://github.com/js-senpai/tg-sandbox/actions/runs/49138756489) | PASS |
| Mini App browser checks | [49138756485](https://github.com/js-senpai/tg-sandbox/actions/runs/49138756485) | PASS |
| Dependency advisory checks | [49138756678](https://github.com/js-senpai/tg-sandbox/actions/runs/49138756678) | PASS |
| SDK packaging spike | [49138756510](https://github.com/js-senpai/tg-sandbox/actions/runs/49138756510) | PASS |
| Database upgrade and rollback | [49138756777](https://github.com/js-senpai/tg-sandbox/actions/runs/49138756777) | PASS |

## Linked binary provenance review — 2026-12-13
All nine workflows passed at ffb61fe185a5235d32c50d63c2225aa275992940 (foundation 49139519134, upgrade 49139519121, advisory 49139519180, SDK 49139519151, MCP 49139519136, frameworks 49139519096, browser 49139519156, runtime 49139519152, packaging 49139519161). Downloaded three real native SDK artifacts 16686343445/16687221282/16686514805; native archive and executable SHA-256 matched manifests. Reproducible read-only DWARF inspection with local Go 1.23.2 passed all three commands; four selected libc files have zero matching line records, capi controls positive; Windows SQLite has 196013 records across 67037 lines but zero within +/-20 of six markers. All 30 marker windows have zero records. nm shows libc init/CAPI symbols, so package linkage exists; Windows objdump unsupported in local older toolchain, PE DWARF succeeded. No proof that constants/types/data or derived C material are absent. New upstream SBOM/notice docs are not proof for pinned releases. Exact upstream source access remains blocked. Full reproducible evidence, exact hashes, commands and closure criteria: docs/plans/2026-12-13-linked-code-provenance.md. No legal clearance, independent review, runtime/dependency/design changes or publication. New docs/helper CI pending.

## Exact generated-source review — 2026-12-13
Obtained all five previously flagged generated Go files via alternate public sources (official SQLite v1.34.5 mirror tag and pinned Matterbridge libc v1.55.3 vendor tree). Full file SHA-256 and lengths matched selected-source-provenance artifacts from fc0e05d, including 10,521,318-byte Windows SQLite file. Identified GCC stddef.h/stdarg.h/limits.h contexts; Linux UUID contains 43 glibc LGPL headings with wrapped notice text, plus one GCC heading. Prior 30 literal marker positions were not exhaustive; actual contributed material and applicable obligations remain unresolved. See docs/plans/2026-12-13-exact-generated-source-review.md for immutable sources, hashes, exact header line references, FSF terms and owner options. At inspection 7ee1a7b workflow categories: foundation 49146444745, upgrade 49146444818, advisory 49146444855, browser 49146444819, MCP 49146444783, frameworks 49146444835, runtime 49146444866, packaging 49146440286 passed; SDK lifecycle queued. PR #2 remains open and targets main. No source vendoring, dependency/runtime/design change, legal clearance, independent review, merge or publication. Documentation-only handoff CI pending.


## Private candidate acceptance
Private installed-artifact acceptance, 2026-12-13: exact frozen candidate e2744cf, Linux x64 CI artifact 16690489198. Local Linux x86_64, Node 22.16.0, Python 3.13.5; clean mode-0700 temporary directory. All three archive hashes and both installed executable hashes match the frozen record (binary fc5c36ee2df176ed0e52a4237c03f5c0c4468e5b96ace096c4e5bc93ceb6ae02). npm install --offline --ignore-scripts --no-audit --no-fund with the two local tarballs and isolated cache; python -m venv and pip install --no-index --no-deps local wheel; exit 0. Run the actual bundled binaries (no source rebuild or override). Eleven acceptance checks passed (exit 0): Node-owned runtime startup, embedded Relay Studio HTTP/assets, control auth/cross-origin rejection, Python attach to Node-owned runtime with Unicode update/reply and continued owner operation after attached close, multi-bot message isolation, snapshot restore, single 429 fault and recovery, invalid UTF-8 rejection with no mutation, persisted SQLite restart with new token and 0600 database, Python-owned independent runtime isolation, byte-exact installed notices in both SDKs. Used synthetic fixture values only; removed temporary installs and database after stopping all owned processes. This is additional local self-acceptance, not independent QA or a new Mac/Windows manual test; their offline install evidence remains CI. No new findings, runtime change, public redistribution, package version change, tag, production deployment or merge. Latest documentation-only HEAD a1e99a2 also passed all nine workflow categories (foundation 49149223074, runtime 49149223044, SDK 49149223099, frameworks 49149223047, MCP 49149223018, browser 49149222964, advisory 49149223075, packaging 49149223134, upgrade 49149222973). Candidate remains e2744cf.
See [candidate record](RC1-CANDIDATE.md). Independent review and public release gates remain open.


## Project license reconciliation — 2026-12-13
At c96b789 selectively integrated the owner-requested Apache-2.0 project license and brand policy from PR #2 head 80026c7 (LICENSE blob 137069b8), without merging the old branch or changing runtime behavior. Source Node SDK metadata Apache-2.0; native npm uses SEE LICENSE IN PROJECT-LICENSE.md; Python uses scoped license text compatible with the pinned setuptools version. All three staged packages are wired to include the exact project license and scoped third-party distinction; existing notice checks retained. New actual-archive assertions added to existing offline installation smoke. GitHub repository visibility is public; existing native SDK artifact uploads are not a private distribution channel. New workflow uploads the SDK manifest only, not the native packages; build and offline installed tests still execute on all three hosts. Historical artifact access/retention is unchanged; no deletion, tag, publishing or merge authorized. This change does not determine the applicable modernc obligations. Frozen technical runtime e2744cf remains the prior verified baseline; package/workflow changes require fresh verification before any release. No new provenance investigation. Six static source predicates passed; full archive validation pending CI. Independent QA unavailable.
Next: verify exact new packaging CI and confirm manifest-only artifacts; then only the remaining concrete distribution obligations and owner approval. Do not re-run previous license provenance research or redesign.


## Scoped packaging verification and active release gates — 2026-12-13
Packaging verification at c96b789: Linux job 151197828381 in run 49151068183 completed successfully. Actual job log confirms exact project license and scoped metadata in all three archives, existing native executable/notice hashes and offline npm/wheel installed smoke. Actual retained outputs: sdk-manifest-ubuntu-latest 16691810983 (1690 bytes) and linked-license-review-ubuntu-latest 16691821037 (53813 bytes); no SDK binary artifact. macOS queued and Windows in progress at inspection, not yet passed. Inspected all nine workflow YAML files at 49e3cb7: only packaging and browser workflows upload artifacts; configured upload paths are SDK manifest, existing license-review reports and PNG screenshots, not native archives. Historical artifacts and old workflow branches unchanged. At 4c867f0 all nine workflow categories passed (foundation 49150675380, runtime 49150675350, SDK 49150675320, frameworks 49150675353, MCP 49150675404, browser 49150675394, advisory 49150675290, packaging 49150675407, upgrade 49150675354). This is prior technical evidence, not a pass for all new packaging checks. No runtime or design changes, no new provenance research, no independent QA or publication.
Consolidated RELEASE-CHECKLIST.md to active gates only; historical checks remain in Git and linked evidence. Next: read existing macOS/Windows job results when available, verify the selected candidate, then stop routine testing. Owner must choose whether to retain native distribution on hold, seek focused review, or authorize a technical alternative; no dependency change or publication authorized. Source-only scope is a possible separate owner decision, not a clearance or executed release.


## Source release preparation — 2026-12-16
At dd57873 all nine workflow categories passed: Foundation 49151340491, Runtime 49151340468, SDK 49151340493, Frameworks 49151340551, MCP 49151340599, Browser 49151340532, Advisories 49151340464, Packaging 49151340530, Upgrade 49151340533. Packaging run 49151340530 all three jobs succeeded; retained SDK manifest IDs Linux 16692066752, macOS 16691024309, Windows 16692440265, plus existing license-review reports; no native SDK archives. Earlier c96b789 run 49151068183 job logs explicitly confirm the project license in all three archives and offline npm/Python installation on all hosts. All 350 tracked blobs at dd57873 inspected by path; no tracked vendor, dist, node_modules, native archive or executable-extension path found. This is path inspection, not an exhaustive content/legal audit. Source release preparation only: propose 0.1.0-rc.1 (source tag), keep current alpha package metadata and private flags; registry names not reserved/verified. Updated Node and Python documentation installation pages with concrete local build and first-test steps, clarified troubleshooting and manifest-only CI. One static red/green content predicate passed; rendered site and actual new quickstart CI pending. Prior SDK lifecycle evidence covers source use; not a new manual source build. No dependency/runtime/design change, tag, publication, merge or deployment. Independent QA unavailable. Native redistribution gate remains open.
Next: check new docs CI, review draft PR #4, finalize source-only release scope and version with owner. Do not change dependencies merely to avoid the unresolved native-distribution issue. No public release without explicit approval.
