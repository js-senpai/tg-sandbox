# ADR 0001 — Shared standalone runtime

Date: 2026-12-12
Status: Proposed baseline, pending owner review and M0 evidence.

Context: Users require native npm and PyPI packages, broad existing Bot API framework integration, offline use and consistent stateful behavior.

Decision: One Go executable serves Bot API and a separate authenticated Control API. SDK wrappers are native TypeScript and Python. Embed React Studio in runtime. Use platform-specific binary distribution, not separate emulation implementations or native FFI. Public website is a dependency-free static build for Cloudflare Pages, separate from local runtime.

Alternatives: TypeScript core packaged as standalone binary, Python core frozen per platform, Rust core. Go balances deployment and implementation effort. Validate actual artifact sizes and platform behavior in M0.

Consequences: One wire contract and test registry; process ownership/packaging become first-class engineering tasks. MTProto is separate research. Production deployment of marketing docs must not expose the Control API. Revisit after real SDK installation and framework tests.
