# M0 native SDK lifecycle
Baseline 8bd0d9687843b364bbb089daf19ff9ccdf2d41c0. Functionality first. Continue draft PR #1. No design changes or publishing.
1. Add real process tests in sdk/node and sdk/python; CI builds the Go binary on Linux, macOS, Windows. RED before implementation.
2. Add --json startup handshake with protocol_version, api_root, bot_token, control_key. Preserve human CLI output. Verify health and both credentials before attach. Restrict URLs to IPv4 loopback, prohibit redirects and proxies, do not log credentials.
3. Implement native Node and Python APIs: start(binary), attach(config), sendMessage/send_message, messages, botApi/bot_api, adapters for the four existing framework targets, stop/close. Attached clients cannot terminate an owned process. Start timeout and cleanup; stop idempotent; no production fallback. Test independently against real compiled binary, invalid handshake/credentials, isolation, post-close calls.
4. Record real CI results; keep M0 open until packaging and continuous native framework polling are verified. SDKs initially require explicit binary path and are source-only. Python sync core, async via thread offload or native adapter later. No npm/PyPI publication.
Team Lead executes sequentially; independent reviewer unavailable. Rollback via reverting slice commits. No main merge.

