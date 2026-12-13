# Security review and release gates

TG Sandbox is a local synthetic test environment, not a production Telegram gateway. Use a trusted user account, directory and local bot/app code. Never supply production tokens, real personal data, payment credentials or untrusted databases.

## Persistence

New database files are created exclusively with mode 0600 (subject to platform semantics). Before SQLite opens the file, existing database leaves and -journal/-wal/-shm sidecars must be regular files, not symbolic links, and private on Unix (no group/other permission bits). No automatic chmod of existing user files. On Windows, use a directory with an appropriate private ACL; POSIX mode bits are not an ACL check. Use a directory owned and writable only by the running user. Parent symlinks, hard links and concurrent hostile file replacement are outside this boundary; SQLite reopens paths. Do not use untrusted database files. Existing overly permissive Unix files must be reviewed, backed up and manually restricted before reopening. No encryption at rest.

## Dependency advisory workflow

The separate Dependency advisory checks workflow runs Go module verification and govulncheck on the selected build toolchain, npm audit on newly resolved Node/browser/MCP test fixture dependency graphs without lifecycle scripts, and pip-audit on Python compatibility requirements. The SDK's unpublished platform packages are not fetched from public registries. Findings, tool failures and unreachable advisory services fail their respective jobs. No auto-fix. Transitive fixture resolution is not locked yet; these scans are point-in-time evidence, not a reproducible SBOM, and do not audit arbitrary user applications or all native browser/OS components.

Go 1.23 is outside upstream's supported window. The first advisory workflow (49105669320) reported 50 reachable standard-library advisories, 50 advisories in fixture aiohttp 3.11.18, and two affected npm packages in the MCP fixture. Node framework and browser fixture scans reported zero. The minimum and CI build toolchain are now Go 1.27.5 (released 2026-12-08); candidate aiogram 3.34.0 and aiohttp 3.14.5 are pinned together, and MCP fixture SDK 1.32.2 is shared between audit and interoperability workflows. The old aiogram pin restricted aiohttp below the fixed releases. New advisory and regression results are required; no findings are waived. The optional Python SDK integration remains caller-managed; the SDK itself has no required third-party dependencies.

References: https://go.dev/doc/devel/release ; https://go.dev/doc/security/ ; https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck ; https://docs.npmjs.com/cli/commands/npm-audit ; https://github.com/pypa/pip-audit .

## Remaining release gates

Review actual advisory results, upgrade the build compiler/dependencies and retest, lock fixture resolution, review licenses and redistributable notices, independently review runtime and browser trust boundaries. A green scan does not certify security. Do not publish or deploy without owner approval.

### Second advisory run
49106038814 passed Python and all three npm checks; govulncheck v1.1.4 crashed on Go 1.27.5. Upgrade scanner to v1.11.0 without reducing analysis scope or suppressing findings. Await actual Go results before claiming remediation. Native aiogram compatibility also required a getMe BotFullInfo response correction, not dependency downgrades.

### Third advisory run
All five jobs in [49106368726](https://github.com/js-senpai/tg-sandbox/actions/runs/49106368726) passed on cc3801b, including Go 1.27.5 with govulncheck 1.11.0. No advisory waivers. This is point-in-time evidence, not a security guarantee. The separate functional regressions are not yet green. CI now captures the audited npm dependency lockfiles and exact Python 3.12 Linux dependency versions after successful scans. Review those generated artifacts before adopting them; they are not yet committed locks. Python capture uses an isolated environment and pip check before auditing the exact pinned graph.

### Verified baseline and lock handoff
All eight workflows at 5323883 passed, including advisory run 49112495866 and all native framework regressions. Reviewed four successful lock artifacts. A restricted read-only transfer workflow verifies exact SHA-256 before emitting only the four public dependency manifests; no repository write access. Lock adoption and identical-graph retest remain pending.

### Audited lock adoption
All four original locks from successful run 49112495866 are now committed byte-for-byte (verified Git blob identities against independently calculated hashes). Read-only transfer 49115971740 passed; temporary workflow removed. Integration and advisory jobs use the same npm ci locks and exact Linux Python 3.12 version snapshot with --no-deps, binary wheels, pip check and exact freeze comparison. The Python lock is a version pin set, not a hash-pinned wheel supply chain. Audit tool dependencies, OS/browser components and caller applications are outside this graph. New locked CI results pending. License collection review remains separate.
