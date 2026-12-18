# ADR 0005 — Native Node.js and Python engines

Status: Owner approved for implementation. Release depends on parity verification.

## Decision

New Node.js and Python packages will each own a local engine. Keep one repository, one shared HTTP contract and independent package releases. The owner approved removing the Go runtime from the active tree. Both engines use shared behavior fixtures and a fixed method inventory. The historical implementation remains accessible through release tags.

Use the language runtimes' HTTP and SQLite facilities. The new storage format has its own version. Existing Go databases are outside the first release and remain usable with the corresponding Go release.

## Consequences

Both implementations must preserve the supported Bot API and control behavior. Shared contract tests cover the same scenarios in both languages. Studio and MCP use the local control API. Each implementation needs its own security, persistence and concurrency checks.

The new packages require no Go executable. Node.js needs a version with the SQLite module and Python needs a build with sqlite3. Runtime and third party license conditions still apply to any code actually distributed.

This decision supersedes [ADR 0001](0001-shared-runtime.md) for new packages after acceptance. Existing tags and published packages remain unchanged.
