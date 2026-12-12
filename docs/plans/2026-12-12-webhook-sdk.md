# Local webhook SDK and framework delivery
Baseline ebcd200efc474cf8e1df39e2b7fbda3aaf3eda9c. Matching Node/Python scoped authorization, set/info/delete helpers and TS types. Explicit authorization remains separate; no auto-grant, no external receiver, no mutation retry. Test child isolation, empty authorization, polling conflict, secret redaction. Add actual loopback HTTP receiver in pinned framework fixtures; validate header, dispatch real /start handler, reply and acknowledge. Preserve existing polling and Business scenarios. No new runtime behavior or dependency upgrades. CI and independent QA limits. Next files/media.

Progress: tests committed at 1095a7b39b02cb268a3e15271b53d8028ca84002; helpers, types and docs implemented. CI pending.

Added real HTTP receiver tests for all four frameworks, checking header, handler reply, acknowledgement and return to polling. CI pending.
