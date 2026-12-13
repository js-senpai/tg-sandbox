# Native dependency license and brand review (initial)

Date: 2026-12-13. Review evidence: packaging run [49115971614](https://github.com/js-senpai/tg-sandbox/actions/runs/49115971614), commit 9529b25d2fdacb61236995772f52d9bd8fcdfa29. Actual archived inventory and candidate file hashes inspected for Linux x64 (8 linked modules), macOS ARM64 (10), Windows x64 (8), all Go 1.27.5 and CGO_ENABLED=0. Artifacts 16676193973, 16676983040, 16676263860 respectively. These are observed module root licenses, not a legal opinion or complete component clearance.

| Linked module (union) | Version | Root license observed |
| --- | --- | --- |
| github.com/dustin/go-humanize | v1.0.1 | MIT |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause |
| github.com/mattn/go-isatty | v0.0.20 | MIT |
| github.com/ncruces/go-strftime | v0.1.9 | MIT |
| github.com/remyoudompheng/bigfft | v0.0.0-20230129092748-24d4a6f8daec | BSD-3-Clause |
| golang.org/x/sys | v0.22.0 | BSD-3-Clause, PATENTS |
| modernc.org/libc | v1.55.3 | BSD-3-Clause, additional notices |
| modernc.org/mathutil | v1.6.0 | BSD-3-Clause, mersenne notices |
| modernc.org/memory | v1.8.0 | BSD-3-Clause, additional Go/mmap notices |
| modernc.org/sqlite | v1.34.5 | BSD-3-Clause, AUTHORS |

Go toolchain root LICENSE and PATENTS also present. libc includes COPYRIGHT-MUSL, LICENSE-GO, honnef.co/go/netdb/LICENSE and AUTHORS. memory includes LICENSE-GO and LICENSE-MMAP-GO. The generated SQLite and libc code provenance and any additional embedded notices need review beyond module root metadata.

## Open finding: GPL text in test data

The libc module archive contains testdata/nsz.repo.hu/libc-test/src/math/crlibm/COPYING (GPL version 2), alongside separate test suite AUTHORS/COPYRIGHT. A license file in a module's test corpus does not establish that its code is in the native binary. Do not bundle that corpus, assume it is linked, or declare GPL clearance based on module-level metadata alone. The packaging collector now emits the selected go list -deps package/file graph under the same pure-Go target build settings; inspect it and upstream generated source provenance before approving a notice bundle. This evidence is pending.

## Fixture dependencies and asset review

Audited Node fixture lock contains 19 package entries, MCP 95, browser 2; their metadata reports MIT, BSD-2-Clause, BSD-3-Clause, ISC or Apache-2.0. These are test dependencies, not part of the source SDK/native runtime package manifest. Python exact Linux fixture snapshot contains 23 packages; not bundled as required SDK dependencies. Metadata alone does not clear their licenses for redistribution. Browser binaries and build tooling are separate scopes.

The development tree has only two image asset paths: site/assets/logo.svg and internal/runtime/studio/logo.svg, identical original Signal Chamber SVG, with local geometry and no referenced images. No third-party logo or font assets found in that file inventory. Site/README/Studio identify the project as independent. This is a source-level check, not trademark clearance or exhaustive rendered review. Existing PR #2 contains Apache-2.0 and proposed brand policy; it remains open and unmerged. No license declaration changes made in this branch.

## Release gates

- Inspect package graph and upstream embedded code notices; identify and preserve all applicable notices in each redistributed native artifact, test packaged bytes.
- Review exact approved project license in PR #2 and reconcile it with development branch, without silently merging.
- Review rendered assets and package metadata; owner approval of name and logo; independent legal/security review if required.
- Re-run locked CI and release candidate checks. No public package publication, deployment or protected-branch merge authorized.

## Selected-file review and development notice bundle
Packaging run 49116433624 passed on all three hosts. Examined archived selected package graphs (Linux 229, macOS 253, Windows 240 packages), with zero selected testdata files or imports on each. The GPL text is in an unselected test corpus; this does not prove generated C source provenance. Reviewed archived notice bytes and fingerprints of complete candidate inventories. The three target fingerprints now gate staging: any change to compiler, linked module versions/sums, notice names/hashes, selected testdata or unreviewed target fails. Preserves exact non-testdata notice bytes (Linux 22, macOS 24, Windows 21 candidate texts), plus labeled manifest and readme in the unpublished native npm tarball and Python wheel. Verifies archive and installed bytes against staging hashes. Source-only npm wrapper does not contain the native runtime. Project LICENSE remains separate in PR #2; no claim of completed legal clearance. Standard library nested third-party licenses and upstream SQLite/libc generated code provenance require additional review before public distribution. New packaging CI pending.

## Integrated verification and additional provenance scope
70aa3f9 packaging 49125951611 passed Linux, macOS and Windows: 24/26/23 notice files including manifest/readme, exact npm and wheel archive bytes and installed hashes. The prior wheel mismatch was a valid .data/purelib spread path, not missing notices. These remain unpublished artifacts. The previous Signal Chamber description is historical: the integrated branch uses original Relay Gate on the public site and Studio; visual contact sheets reviewed from 49125951557, no official mark identified in these reviewed screenshots, no trademark clearance. Selected Go graphs contain vendored x/crypto, x/net, x/sys and x/text; collecting only Go root notices is insufficient to establish coverage. New separate evidence collects exact selected package/ancestor notice candidates, plus selected modernc libc/sqlite file hashes and bounded license/provenance marker positions. The SQLite project describes SQLite itself as public domain (https://sqlite.org/copyright.html), not the surrounding Go port. Go vendor layout reference: https://go.dev/src/README.vendor . The pinned libc upstream pthread_linux_amd64.go contains GNU license comments (https://gitlab.com/cznic/libc/-/blob/v1.55.3/pthread/pthread_linux_amd64.go); presence in upstream source does not prove selection or linked licensing. Review actual selected-file evidence and context before any legal conclusion. No automatic expansion of the existing reviewed development notice bundle; new evidence CI pending. Project license remains PR #2.
