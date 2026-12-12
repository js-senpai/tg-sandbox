# M0 native SDK lifecycle
Baseline 8bd0d9687843b364bbb089daf19ff9ccdf2d41c0. Functionality first. Continue draft PR #1. No design changes or publishing.
1. Add real process tests in sdk/node and sdk/python; CI builds the Go binary on Linux, macOS, Windows. RED before implementation.
2. Add --json startup handshake with protocol_version, api_root, bot_token, control_key. Preserve human CLI output. Verify health and both credentials before attach. Restrict URLs to IPv4 loopback, prohibit redirects and proxies, do not log credentials.
3. Implement native Node and Python APIs: start(binary), attach(config), sendMessage/send_message, messages, botApi/bot_api, adapters for the four existing framework targets, stop/close. Attached clients cannot terminate an owned process. Start timeout and cleanup; stop idempotent; no production fallback. Test independently against real compiled binary, invalid handshake/credentials, isolation, post-close calls.
4. Record real CI results; keep M0 open until packaging and continuous native framework polling are verified. SDKs initially require explicit binary path and are source-only. Python sync core, async via thread offload or native adapter later. No npm/PyPI publication.
Team Lead executes sequentially; independent reviewer unavailable. Rollback via reverting slice commits. No main merge.


## Packaging spike extension
Build native SDK tarballs and platform-tagged Python wheel from the same Go executable on each CI OS. Root npm package uses platform-specific optional runtime package names; offline install of both local tarballs in a clean directory. Python wheel contains native binary; use native Linux tag (not manylinux), explicit macOS/Windows architecture tags. Verify clean install, default launch, CJS/ESM import, Python import and actual local API roundtrip. No registry publish. Names provisional. CI artifacts are development-only. Independent QA remains pending.

## Execution ledger
- SDK RED: 94bb3b473dc9e383486009d92b4af4b59063e29d, run 48975404581 failed on missing SDK modules (compile/import RED).
- SDK GREEN: b3766152a81d597cba4dcd8fd01bd647cdb8421a, run 48975537488 passed two Node and two Python tests on each OS. Runtime, foundation and framework suites passed.
- Packaging RED: c50a84d0f1421dd680ff886b27562ee6731b37d7, run 48975689295 failed because packaging builder was missing.
- Packaging implementation: 61579577d3a2cbdd7051aa5853c9eb96769aa23a, run 48975783989 passed Linux amd64 and macOS arm64 npm/Python installation smoke; Windows amd64 passed npm smoke and wheel build/install, Python HTTP request failed after startup. Windows source lifecycle passed in 48975783994. No root cause established. Added sanitized diagnostic and repeated request checks in 04bc60fe84953d944e7a4e22290d162eeedd83f4. Diagnostic run 48975998271 at handoff: package (ubuntu-latest): success; package (macos-latest): success; package (windows-latest): in_progress.
- Documentation: docs/SDK.md. All changes stay on draft branch, no design changes, no registry publication. Self-review only; independent agents unavailable. M0 remains open for Windows wheel diagnosis and native continuous polling lifecycle.

