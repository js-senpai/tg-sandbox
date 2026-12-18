# Remove the Go runtime

The owner requested a repository containing the standalone Node.js and Python engines. Remove the Go runtime, build and release automation from the active tree. Keep old release tags and historical evidence.

Use the two engines for shared HTTP behavior comparison and retain the historical method inventory as test data. Verify both archives, platform checks, framework fixtures and site before publication.

## Verification

- Node SDK and workflow policy checks passed 48/48.
- Python SDK passed 55/55. Shared HTTP and MCP suites passed 23/23 against each engine.
- Direct engine comparison matched 49 scenario responses and 47 method validation responses.
- The npm archive and Python wheel installed into clean local environments and passed identity, messaging and persistence checks.
- Locked Telegraf, grammY, aiogram and python-telegram-bot scenarios passed against both engines. Native polling passed for all four and concurrent Node bot polling passed.
- Studio and Mini App browser fixtures passed for both engines with local Chromium 156. The pinned Playwright download returned HTTP 403 in this environment.
- The exact PR commit still needs hosted verification before a protected merge and registry publication.
