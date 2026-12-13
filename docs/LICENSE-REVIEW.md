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
