# Node SDK (unreleased)
Requires Node 22+ and an explicitly built Go executable. The development packaging spike can bundle a platform runtime; explicit binary path works from source.
From the repository root: build with go build -o sandbox-sdk.exe ./cmd/sandbox.
Import Sandbox from this directory's index.mjs or require index.cjs. Call await Sandbox.start({binary: './sandbox-sdk.exe'}). Use sandbox.token and sandbox.adapters.telegraf() or .grammy() with the respective bot constructor. Await sandbox.sendMessage('/start'), sandbox.messages(), and sandbox.stop() in finally. Sandbox.attach(sandbox.config) verifies and attaches to an existing local runtime; stopping an attached client never stops the owning process. Keep config private: it contains local credentials. No automatic production fallback. Installed development packages may use Sandbox.start() to resolve the platform-specific runtime. See scripts/package-sdk.py. Package names are provisional; publishing is not authorized.

