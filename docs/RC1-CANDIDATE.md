# Technical RC1 — frozen candidate (unpublished)

Date: 2026-12-13. The immutable technical RC1 candidate is source commit e2744cf00a6ccd2db6ce5d6fce244ae8dafbfbc7 (not the later documentation commit). All nine workflow categories passed on this exact commit. Runtime job 151190895068 logs confirm TestURLFormUTF8Boundary (nine subcases), TestURLFormUTF8RejectsBeforeMutation, race tests, vet, build and process smoke. Packaging run 49148878066 passed offline installation on Linux x64 (job 151190895216), macOS ARM64 (151190895327) and Windows x64 (151190894958). Downloaded three actual SDK ZIP artifacts and used a read-only Python standard-library check: exact archive name set, SHA-256 of each of the three archives per platform, one native executable in each runtime npm archive and wheel, identical executable SHA-256 to manifest, exact notice hash map (33/33/32 files) all passed on all three. This is manifest consistency, not a signature or reproducible-build claim. No installation executed locally; installed-artifact verification is from CI. No independent QA, public package publication, tag, deployment or merge. Package metadata intentionally remains 0.0.0-alpha.0 / 0.0.0a0; RC1 is an internal candidate identifier only. Public redistribution obligations for modernc remain unresolved and project-license reconciliation/owner publication approval remain open. Existing CI artifacts have seven-day retention; if expired, rebuild the exact frozen commit and verify new artifacts, not a moving branch. Do not begin new feature work or repeat completed license research for this candidate.

## Verified CI

| Workflow | Run | Result |
| --- | --- | --- |
| Foundation checks | [49148878057](https://github.com/js-senpai/tg-sandbox/actions/runs/49148878057) | PASS |
| Runtime checks | [49148878085](https://github.com/js-senpai/tg-sandbox/actions/runs/49148878085) | PASS |
| Native SDK lifecycle | [49148878016](https://github.com/js-senpai/tg-sandbox/actions/runs/49148878016) | PASS |
| Framework compatibility slice | [49148878025](https://github.com/js-senpai/tg-sandbox/actions/runs/49148878025) | PASS |
| MCP client interoperability | [49148878014](https://github.com/js-senpai/tg-sandbox/actions/runs/49148878014) | PASS |
| Mini App browser checks | [49148878020](https://github.com/js-senpai/tg-sandbox/actions/runs/49148878020) | PASS |
| Dependency advisory checks | [49148878022](https://github.com/js-senpai/tg-sandbox/actions/runs/49148878022) | PASS |
| SDK packaging spike | [49148878066](https://github.com/js-senpai/tg-sandbox/actions/runs/49148878066) | PASS |
| Database upgrade and rollback | [49148878015](https://github.com/js-senpai/tg-sandbox/actions/runs/49148878015) | PASS |

## Exact candidate packages

| Platform | CI artifact ID | Native binary SHA-256 | Notice files |
| --- | --- | --- | ---: |
| Linux x64 | 16690489198 | `fc5c36ee2df176ed0e52a4237c03f5c0c4468e5b96ace096c4e5bc93ceb6ae02` | 33 |
| macOS ARM64 | 16690153575 | `cdaddd9a25216b56c85c3b44751019fbf241d7fb57fdcc6327f00741464f8adf` | 33 |
| Windows x64 | 16691036990 | `1f075f729d081b5c44f368081e368c8f907a11fceb7488b1566e8ae843e5b210` | 32 |

All use Go 1.27.5. Archive SHA-256 values checked against each artifact's manifest.json:

| Archive | SHA-256 |
| --- | --- |
| Linux npm wrapper | `46f3b94f383f7ed40be30a2f1e49a9ecd2dcc938dde7f948246a6ba8e828f08f` |
| Linux npm runtime | `25947034fc23190b0dc9111a2c1d8fe7360475c33a2eeb758e6aaff668898663` |
| Linux wheel | `1598b50982ce6861ed5cc23d48414fd0d79297d31c27629dc68f08eb059d3d70` |
| macOS npm wrapper | `46f3b94f383f7ed40be30a2f1e49a9ecd2dcc938dde7f948246a6ba8e828f08f` |
| macOS npm runtime | `f7b1d4effb6668b59c29e1a4f1d2dc5bdb1f747e979528bef77098c5cb1cbade` |
| macOS wheel | `5e54a4f27c09c9edfecc641cbdc0ae547942257170325f64ecd371df886f3c6d` |
| Windows npm wrapper | `61cbb777053e6738c052d0d79309998772a799458c46bd4c67e6c6a7ae57cc36` |
| Windows npm runtime | `85fca5d4ab265e161ad9eb9d946c3e2ec4f5af866845217f4dc23d5d575fd464` |
| Windows wheel | `96900ab60f5b78e0c570d183166e51f09d0e3c99ff8be8cc0e1caff02016da97` |

## Candidate release notes (internal)

- Local synthetic Bot API runtime, shared native Node.js/Python SDKs, multi-bot conversations and supported media, groups/channels, Business, Mini Apps, virtual Stars, snapshots, scenarios, fault injection and MCP subset.
- Relay Studio: seven workspaces, original landing mark, dark palette, responsive and keyboard improvements.
- Runtime validation: serialized JSON and decoded query/form UTF-8 validation; local-only trust boundaries and synthetic credentials.
- Verified scope: Linux x64, macOS ARM64 and Windows x64 native SDK lifecycle/installation; Linux framework fixtures Telegraf 4.16.3, grammY 1.35.0, aiogram 3.34.0 and PTB 22.4. No full Telegram or MTProto parity, no all-version/platform claim. Historical Linux database migration/backup rollback only.
- Known gates: independent review unavailable; public redistribution and project-license obligations remain open. No release authorization. Source version metadata remains pre-alpha.

Next: targeted private candidate acceptance/independent review if available; resolve only concrete findings. If a code or package metadata change is made, select a new immutable candidate and verify its own CI/artifacts. Public release is a separate decision.


## Private installed-artifact acceptance

Private installed-artifact acceptance, 2026-12-13: exact frozen candidate e2744cf, Linux x64 CI artifact 16690489198. Local Linux x86_64, Node 22.16.0, Python 3.13.5; clean mode-0700 temporary directory. All three archive hashes and both installed executable hashes match the frozen record (binary fc5c36ee2df176ed0e52a4237c03f5c0c4468e5b96ace096c4e5bc93ceb6ae02). npm install --offline --ignore-scripts --no-audit --no-fund with the two local tarballs and isolated cache; python -m venv and pip install --no-index --no-deps local wheel; exit 0. Run the actual bundled binaries (no source rebuild or override). Eleven acceptance checks passed (exit 0): Node-owned runtime startup, embedded Relay Studio HTTP/assets, control auth/cross-origin rejection, Python attach to Node-owned runtime with Unicode update/reply and continued owner operation after attached close, multi-bot message isolation, snapshot restore, single 429 fault and recovery, invalid UTF-8 rejection with no mutation, persisted SQLite restart with new token and 0600 database, Python-owned independent runtime isolation, byte-exact installed notices in both SDKs. Used synthetic fixture values only; removed temporary installs and database after stopping all owned processes. This is additional local self-acceptance, not independent QA or a new Mac/Windows manual test; their offline install evidence remains CI. No new findings, runtime change, public redistribution, package version change, tag, production deployment or merge. Latest documentation-only HEAD a1e99a2 also passed all nine workflow categories (foundation 49149223074, runtime 49149223044, SDK 49149223099, frameworks 49149223047, MCP 49149223018, browser 49149222964, advisory 49149223075, packaging 49149223134, upgrade 49149222973). Candidate remains e2744cf.

| Check | Result |
| --- | --- |
| Node-owned bundled runtime startup | PASS |
| Embedded Relay Studio HTTP and dark theme asset | PASS |
| Control authentication and cross-origin rejection | PASS |
| Python attaches to Node-owned runtime; Unicode update and reply; attached close does not stop owner | PASS |
| Multi-bot message isolation | PASS |
| Snapshot restore | PASS |
| Single 429 fault and recovery | PASS |
| Invalid UTF-8 rejected without history mutation | PASS |
| SQLite restart, mode 0600, fresh synthetic token | PASS |
| Python-owned runtime and independent process isolation | PASS |
| Byte-exact installed notices in both SDKs | PASS |

Next: private owner/independent QA acceptance if available, then the separate public-distribution decisions. Do not keep repeating green self-checks or publish before the existing gates are satisfied.
