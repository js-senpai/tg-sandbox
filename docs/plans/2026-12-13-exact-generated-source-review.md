# Exact generated-source review and release decision

Date: 2026-12-13. Review baseline 7ee1a7b52ee0016fce56c2e97703441824477f09. The most recent fully green baseline is ffb61fe. At inspection, eight workflow categories at 7ee1a7b had passed, native SDK lifecycle remained queued. This report advances the source-provenance review; it does not grant legal clearance.

## Verified source identity

Local direct Go proxy retrieval failed DNS resolution, and browser access to the pinned module ZIPs failed. Alternative public retrieval succeeded: the SQLite official GitHub mirror tag v1.34.5 resolves via unsigned annotated tag 28e0fb090836ee17a07295c48cc4ddaec01f68a2 to commit 15818ab7fe22935c740f0bf5069901a1314799d0. Four libc files were obtained from the public Matterbridge vendored tree at immutable commit c4157a4d5b49fce79c80a30730dc7c404bacd663, whose vendor/modules.txt identifies modernc.org/libc v1.55.3. That vendor tree is a byte source, not a licensing authority.

Read the complete source contents through the GitHub API. Computed SHA-256 over the full ASCII file bytes using a local JS SHA-256 implementation checked against the standard abc test vector. All five file lengths and hashes matched the previously checksum-verified Go module source inventory (artifacts 16683547603, 16684200860, 16683463098). No source files copied into this repository, no dependency upgrades, no upstream contact.

| File | Source bytes | SHA-256 | Immutable source |
| --- | ---: | --- | --- |
| libc uuid/uuid/uuid_linux_amd64.go | 87608 | c677ffac9af69102fabc82443b8799b4071c7ead9f02237bb2f01af7782af428 | [vendor blob dfd5ff6](https://github.com/42wim/matterbridge/blob/c4157a4d5b49fce79c80a30730dc7c404bacd663/vendor/modernc.org/libc/uuid/uuid/uuid_linux_amd64.go) |
| libc limits/limits_darwin_arm64.go | 44231 | 18f29c5468917d8a0a56c7c7cc26c2c748a0363eb6ca7c14e0806cc3d1bf16c7 | [vendor blob d27a72e](https://github.com/42wim/matterbridge/blob/c4157a4d5b49fce79c80a30730dc7c404bacd663/vendor/modernc.org/libc/limits/limits_darwin_arm64.go) |
| libc limits/limits_windows_amd64.go | 17041 | 10d046135b1e603032b66066cab88ce8a42f28b7d8e749fa3d8347e4e9394e16 | [vendor blob de7ff71](https://github.com/42wim/matterbridge/blob/c4157a4d5b49fce79c80a30730dc7c404bacd663/vendor/modernc.org/libc/limits/limits_windows_amd64.go) |
| libc pthread/pthread_windows_amd64.go | 47046 | 412c0c2943c5dce4d82e30ced64c48e937d661c234962fec9886202d3d8a7005 | [vendor blob 2ba486f](https://github.com/42wim/matterbridge/blob/c4157a4d5b49fce79c80a30730dc7c404bacd663/vendor/modernc.org/libc/pthread/pthread_windows_amd64.go) |
| sqlite lib/sqlite_windows.go | 10521318 | cfea064d3ef4bd62f163b7c3113bfaab568199405bab15391a3e3da84545061f | [official mirror blob 6afacb3](https://github.com/modernc-org/sqlite/blob/15818ab7fe22935c740f0bf5069901a1314799d0/lib/sqlite_windows.go) |

## Source context findings

| File | Header origin evidence in the exact source | License leads |
| --- | --- | --- |
| Linux UUID | FSF header notices, sys/types.h, time.h, bits/types.h references and translated C type declarations; GCC stddef.h explicitly identified at 1747. | glibc LGPL-2.1-or-later and GCC GPL-3-or-later with Runtime Library Exception 3.1 |
| macOS limits | GCC copyright blocks 173 and 875; limits.h wrapper/syslimits.h and numeric limit definitions comments. | GCC exception; Apple/other headers still separate review scope |
| Windows limits | GCC copyright blocks 158 and 352; limits.h wrapper and integer range comments. | GCC exception; MinGW public-domain notices separately present |
| Windows pthread | stddef.h source annotation near 630 and title at 655; GCC copyright blocks 632, 741, 793; limits.h wrappers and integer range comments. | GCC exception; MinGW notices separate |
| Windows SQLite | GCC block 26423–26444 followed by stddef.h title 26447; GCC block 300765–300786 followed by stdarg.h title 300789. | GCC exception for these identified headers, not a blanket determination for SQLite translation |

Critical correction to earlier marker reports: the 30 recorded GNU-marker lines were literal single-line pattern matches, **not the total number of GNU notices or obligations**. Full Linux UUID content has 44 FSF copyright headings; classification using a 24-line window found 43 glibc headings with LGPL text split across two comment lines and one GCC heading. These are heading occurrences, not 43 unique files or linked components. Exact source additionally has translated declarations with C header annotations. The bounded earlier scanner could miss wrapped notices; never describe that collector as exhaustive. The previous binary DWARF analysis remains a separate valid observation: zero rows for the four libc source files and no rows in the SQLite marker windows. It does not establish that constants, types, declarations or compiler-derived data are absent.

## Legal decision points (not a legal opinion)

The [LGPL 2.1 text, section 5](https://www.gnu.org/licenses/old-licenses/lgpl-2.1.dbk) distinguishes limited header-derived material from other potentially derivative object code; verify actual contributed material, not only surrounding comments or the absence of machine-code line records. Sections 5–6 and any applicable obligations need review if material exceeds that limited scope or the executable incorporates library portions.

The [FSF GCC Runtime Library Exception FAQ](https://www.gnu.org/licenses/gcc-exception-3.1-faq.html) discusses eligible compilation processes and independent modules, including processes without GCC. Determine the exception's application to the actual upstream translation and combined target code; a license header is evidence of the stated exception, not proof that every condition is satisfied. The exact original GCC/glibc release revisions and per-construct provenance remain unverified. Do not assume that all generated code is cleared by the BSD module root license or by SQLite's public-domain dedication. Do not claim GPL necessarily applies to the whole project.

## Owner decision and closure criteria

1. Recommended: retain current verified development baseline and obtain a focused independent open-source license review of these exact files, using this source table and the binary evidence report. Review the actual header-derived contributions, exception eligibility, and required notices/source or relinking obligations, if any. No independent review available in this session.
2. If a documented technical alternative is desired, authorize an isolated comparison branch for a paired SQLite/libc update with version-specific upstream third-party notices and SBOM. Retest storage compatibility, dependency advisories, three-host packaging, license provenance and all nine workflows before adoption. A newer SBOM is not automatic clearance. No update is made here.
3. If external review or a dependency update is not authorized, keep the development candidate unpublished. Do not remove the license gate or label it a public RC1.

Project license PR #2 is separately open, targets main and reports mergeable=true at inspection; this is not an approval to merge it. Confirm owner license/brand decision and independent runtime/browser review before public release. Existing functionality and design unchanged.
