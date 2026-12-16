# Business SDK and framework verification
Baseline 6ebd43b0c23543ebfe8e5d60c586e1f869118990. Add matching Node/Python convenience wrappers for authenticated scoped Business control methods, typed Node responses, no simulation logic in SDK. Encode connection IDs in query strings, validate positive IDs/booleans and retain server validation, no mutation retries. Test child-bot isolation, permissions, expiration, read and edit/delete fixture events. Extend pinned compatibility fixtures for grammY 1.35.0, aiogram 3.18.0, python-telegram-bot 21.11.1 with business_message dispatch, getBusinessConnection, reply and acknowledgement. Telegraf 4.16.3 remains ordinary-command evidence only; do not claim Business compatibility. No dependency upgrades, global owner state, visual or branding changes. Tests first, GitHub CI, independent QA unavailable. Rollback by reverting commits; no schema change.

Progress: test-first commit 472a22a850fb29496dee1d93769a62e62f997ebc; SDK wrappers, types and docs implemented. Framework scenarios next; CI pending.

Added separate Business fixture runs for grammY, aiogram and PTB; no dependency version changes. CI pending.

Correction: Python framework RED from 48983176609: legacy aiogram requires can_reply. Compatibility-only pins updated to rights-aware aiogram 3.20.0.post0 and PTB 22.4, no runtime shim. Both Python handlers assert rights.can_reply. Older ordinary-command evidence remains historical; new verification pending.

Verification: 48984833959 both framework jobs passed with actual Business dispatch/lookup/reply/isolation/acknowledgement in grammY, aiogram and PTB; ordinary commands passed in all four. SDK, packaging, runtime and foundation passed in the same corrected cycle. No full compatibility claim.
