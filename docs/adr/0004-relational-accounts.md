# ADR 0004 — Normalize account identities and memberships
Date: 2026-12-12
Status: implemented, CI and independent review pending.

Decision: SQLite schema v2 stores current user identities by composite scope/user key and memberships by bot/user key. Shared profiles use scope 0; local fixture and ambiguous legacy IDs remain bot-scoped. Use relational rows as authority at startup; omit accounts from stored snapshots. Migrate v1 in a transaction and bump revisions for all partitions. Preserve historical message/update wire payloads and settings snapshots. Single active writer remains supported; optimistic revision checks reject stale changes. Foreign key constraints and startup validation reject inconsistent data.

Consequences: no duplicate shared profile storage in snapshots, independent membership flags, compatible HTTP/SDK surface, transactional rollback. Whole partition snapshots and in-memory account maps remain; messages and updates are not normalized yet. No downgrade path; back up stopped database before upgrading. No external service or credential storage.
