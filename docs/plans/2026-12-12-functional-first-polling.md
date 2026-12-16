# Functional-first M0: polling contracts

Baseline 30b2495bdee6d7068326af8b698a026262223022. Owner requests functionality before visual design. Continue existing draft branch; leave site and Studio styling untouched. Team Lead performs inline execution because no native agent runner is exposed; independent review remains required before merge.

## Scope
Implement immediate and cancellable long polling, offset acknowledgement including negative offsets, sticky allowed_updates for the only emitted update type (message), polling bootstrap getWebhookInfo/deleteWebhook without webhook delivery, and bot_command entities for initial slash commands. Form and JSON support. Bound long polling to 50 seconds; make server timeouts compatible. No actual webhook delivery, SQLite, media, Business, new UI or full Telegram parity. 
## Acceptance
Add failing tests before code, run CI, implement minimal behavior, run race/vet/build/process smoke and existing site checks. Test empty timeouts, cancellation, filters, negative offsets, invalid params and drop_pending_updates. Then prepare source-only framework integration fixtures pinned by version; only claim passed scenarios. No publication, merge or production deployment.
## References
https://core.telegram.org/bots/api#getupdates
https://core.telegram.org/bots/api#deletewebhook
https://core.telegram.org/bots/api#getwebhookinfo
https://core.telegram.org/bots/api#messageentity


## Execution evidence
- RED: run 48974853524 failed four new behavior tests on baseline. Existing three passed.
- GREEN: runtime implementation 0b89496cb52c4a7ef7aeee4f486d3ce7304127f8; run 48974962259 passed seven race-enabled Go tests, vet, build and smoke.
- Framework fixtures 3fd77bc77dd696aadcf6a70124e3092c8353c743; run 48975084736 passed Telegraf 4.16.3, grammY 1.35.0, aiogram 3.18.0, PTB 21.11.1 real command-dispatch roundtrips. Runtime 48975084721 and foundation 48975084666 also passed.
- No visual changes. Documentation and capability label only. M0 remains open: SDK launch/attach/stop, continuous polling lifecycle and cross-platform packaging.
- Self-review only; independent QA and native host subagent execution unavailable. CI is Linux-only for this slice. No upstream contract run or full parity claim.

