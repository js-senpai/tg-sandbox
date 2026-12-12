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

