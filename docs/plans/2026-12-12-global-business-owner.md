# Global Business owner activation
Baseline 13eb90cd35dc4a7a0de36e50c09b7ae40461cab5. Global switch for explicitly shared virtual identities only; fixture and ambiguous legacy users remain local. Propagate to existing memberships and inherit on attach; disabling revokes every active connection in one transaction, with preflight queue capacity and rollback. Bot eligibility, connection rights, selection and history remain per bot. Re-enable does not reconnect. Migrate old divergent switches using union of enabled memberships on open, preserving enabled connections without granting new connections; persist atomically with revisions, no events. No external network, no UI/branding changes. Test global switch, late attach, local fixture, queue-full and database-trigger rollback, restart. CI and independent QA limits. Next: Webhooks.

Progress: tests committed at 1ed979d45804c221306b4b0fb78d508ecea9ca3c; global owner switch, attach inheritance, startup reconciliation and documentation implemented. CI pending.

Added regression for divergent legacy snapshots, preservation of active connections, no fabricated events, revision increments and idempotent reopen. CI pending.
