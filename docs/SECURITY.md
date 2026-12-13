# Security review and release gates

TG Sandbox is a local synthetic test environment, not a production Telegram gateway. Use a trusted user account, directory and local bot/app code. Never supply production tokens, real personal data, payment credentials or untrusted databases.

## Persistence

New database files are created exclusively with mode 0600 (subject to platform semantics). Before SQLite opens the file, existing database leaves and -journal/-wal/-shm sidecars must be regular files, not symbolic links, and private on Unix (no group/other permission bits). No automatic chmod of existing user files. On Windows, use a directory with an appropriate private ACL; POSIX mode bits are not an ACL check. Use a directory owned and writable only by the running user. Parent symlinks, hard links and concurrent hostile file replacement are outside this boundary; SQLite reopens paths. Do not use untrusted database files. Existing overly permissive Unix files must be reviewed, backed up and manually restricted before reopening. No encryption at rest.

## Dependency advisory workflow

The separate Dependency advisory checks workflow runs Go module verification and govulncheck on the selected build toolchain, npm audit on newly resolved Node/browser/MCP test fixture dependency graphs without lifecycle scripts, and pip-audit on Python compatibility requirements. The SDK's unpublished platform packages are not fetched from public registries. Findings, tool failures and unreachable advisory services fail their respective jobs. No auto-fix. Transitive fixture resolution is not locked yet; these scans are point-in-time evidence, not a reproducible SBOM, and do not audit arbitrary user applications or all native browser/OS components.

Go 1.23 is no longer in upstream's two-major-version security support window as of 2026-12-13. Go 1.26.12 and 1.27.5 were released 2026-12-08 with security fixes. Upgrade and regression-test the release build toolchain before shipping any binary. The minimum source version has not been changed in this slice.

References: https://go.dev/doc/devel/release ; https://go.dev/doc/security/ ; https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck ; https://docs.npmjs.com/cli/commands/npm-audit ; https://github.com/pypa/pip-audit .

## Remaining release gates

Review actual advisory results, upgrade the build compiler/dependencies and retest, lock fixture resolution, review licenses and redistributable notices, independently review runtime and browser trust boundaries. A green scan does not certify security. Do not publish or deploy without owner approval.
