# M1 persistent state slice
Baseline 0cee2333fd4e627e82ed3de2c55290900884c77f. Owner requested continuation; functionality first, no design changes. Team Lead executes sequentially; independent review unavailable.
- RED: restart, stale writer, storage failure tests against Open(path, token, key) and Close.
- GREEN: optional SQLite persistence with pure-Go modernc driver, schema version, atomic state snapshot and optimistic revision. Persist message history, queue/offset, filters, callback state and counters in one transaction before acknowledging a mutation. Failed writes roll back in-memory state; no false success. Default remains isolated ephemeral memory. Database contains synthetic domain state, not control credentials; fresh credentials per process. Single active writer per DB supported; stale writes fail 503, reopen required. Snapshot schema is transitional until normalized multi-account model; no claim of multi-user support.
- CLI -db and SDK opt-in databasePath/database_path, restart process smoke. Preserve existing APIs and packaging CGO=0. Pin dependency and commit go.sum. Validate race, vet, build and cross-platform SDK/package regressions. Do not publish or merge.
- Next: normalized users/bots/chats and per-bot queues; no design, media, webhook or Business in this slice.

## Evidence
- RED 677a232f5eb947948e67d1a22f4bf93c49572d5a, run 48977063496: Open undefined as expected. Dependency resolution via CI 48977089804; checked in generated go.mod/go.sum, removed temporary workflow.
- GREEN 166f9e77a4f3ea5ffdd1d773e9a8b8452ee5f297, run 48977232717: 12 tests, race, vet/build, process smoke passed. SDK restart tests 48977232727 passed on Linux/macOS/Windows. Framework 48977232719 passed. Packaging 48977232732 Linux/macOS passed; Windows Python wheel reset 10054, child alive. Later bounded safe-read mitigation, evidence in STATUS. No claim root cause solved.
- Separate account slice implemented afterward; normalized storage still deferred. Independent QA and local clone unavailable.
