# ADR 0002 — Atomic transitional SQLite state
Date: 2026-12-12
Status: implemented in development branch; independent review pending.

Context: Need opt-in restart persistence without sacrificing default isolated ephemeral tests or native package builds.

Decision: modernc.org/sqlite v1.34.5, CGO-free. One versioned row stores a bounded JSON snapshot of current account map, messages, updates, callbacks, counters and filters. Optimistic revision prevents stale writer overwrite. Commit before responding; roll back state on failure. Credentials regenerate per process. One active writer; stale reads are possible if multiple processes open same file. No claim of normalized schema or concurrent multi-writer support.

Consequences: Simple atomic migration from in-memory runtime and easy restart tests. Whole-state serialization is O(state size), and 64 MiB payload cap limits persistent mode. Future multi-bot model should normalize tables, introduce explicit migrations, enforce per-bot queue boundaries and improve storage performance. Preserve legacy default chat 100001 and version-1 snapshots. Data is synthetic but not encrypted. No external egress.
