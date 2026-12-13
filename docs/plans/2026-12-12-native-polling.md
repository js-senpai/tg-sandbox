# M0 native polling lifecycle and next functional slice
Baseline 080450869ae18c55025379fd0f462c254ce8ec8d. User requested continuation; no design changes. Team Lead executes sequentially; native specialist delegation unavailable. Verify Windows packaging diagnostics before claiming support. Two subsequent packaging runs passed Windows after an isolated transport failure; preserve evidence and treat underlying cause as unconfirmed.

## Acceptance
- Exercise actual Telegraf launch, grammY start, aiogram Dispatcher.start_polling, PTB Updater.start_polling using SDK adapters and owned executable. Send two commands, observe exact replies, confirm acknowledgements, stop native loop and verify queue empty.
- No external Telegram access or credentials. Bounded CI time, no weakening tests to pass. Preserve original command-dispatch and packaging checks.
- M0 implementation exit evidence: four pinned framework polling lifecycles on Linux, native SDK and install checks on three host combinations. Independent QA remains an explicit release gate. No release/merge.
- After green, start M1 stateful interactive messages (inline keyboards and callback queries) if scope permits; separate execution plan and RED/GREEN evidence.

## Evidence
- 29d1ac731f18b3dd6d375e4e24f70b6a899ed053, CI 48976288901: all four native lifecycle fixtures passed. Windows package runs 48975920938 and 48975998271 passed all three platform jobs. Initial failure not reproduced; no confirmed root cause. M0 implementation exit evidence obtained, independent QA outstanding. No visual work.
