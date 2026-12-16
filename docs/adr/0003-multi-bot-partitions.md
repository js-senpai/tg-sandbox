# ADR 0003 — Multi-bot partitions before shared identity migration
Date: 2026-12-12
Status: implemented on development branch; independent review pending.

Decision: reuse the existing per-bot runtime state behind one root registry. Each bot has independent token, private users, queues, callbacks, keyboard and message state. Control requests scope by ID; existing default paths remain unchanged. Limit to 32 bots. Store additional identities and revisions in sandbox_bots, preserving the legacy root snapshot. Create bot and advance root revision atomically. Never persist synthetic tokens; regenerate on restart. The environment control key is global, not a tenant credential.

Consequences: low-risk incremental routing and restart support, existing SDKs remain compatible, but profiles are partition-local and SQLite payloads remain snapshots. Full normalization, shared identities, per-bot memberships and global resource limits require a subsequent migration. No bot deletion or manual token rotation, no production claims. Older development binaries do not understand additional bots; back up the stopped database before changing versions.

