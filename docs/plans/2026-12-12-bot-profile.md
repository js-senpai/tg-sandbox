# Bot profile metadata — M1

Baseline: a9b2c2d62ce112099340d02122f3e9297316a819. Functionality first; no visual changes or third-party logos. Scope: set/getMyName, set/getMyDescription, set/getMyShortDescription. Per-bot localized metadata, length limits 64/512/120, empty or omitted value clears override, default name falls back to original synthetic name; localized reads fall back to default as simulator policy. getMe, bot list/credentials and new outbound messages reflect default name; old messages remain historical. Keep immutable registry identity and snapshot overrides under partition mutex. No upstream parity claim, photos, menu buttons, shared users or storage normalization in this slice.

Acceptance: strict params, no cross-bot leak, language isolation/fallback, name consistency, restart, stale-write rollback, race regression. Official reference: https://core.telegram.org/bots/api#setmyname. Tests first; red/green GitHub Actions; update status. No independent specialist available. Rollback: revert feature commits; existing snapshots remain readable, older binaries may drop overrides on write.

Progress: test commit d4a99b50c2915ef4eb1860159917590211c3b1ea pushed; handlers, snapshot persistence and identity projection implemented next. RED and GREEN evidence pending; no independent QA. No UI changes.
