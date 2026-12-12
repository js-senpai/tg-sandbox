# Blue Studio and M0 vertical slice
Baseline 8f97985bf7472ea435ad767cf467224c454ac559. User explicitly requested development start and Telegram-inspired blue for landing and Studio. Team Lead executes sequentially; no native subagents exposed. Branch feat/blue-studio-m0. Do not merge or publish.
- Task 1: add runtime HTTP contract tests and CI, observe RED (missing New).
- Task 2: implement isolated in-memory handler New(token, controlKey string) http.Handler; GET /health, getMe/getUpdates/sendMessage, authenticated GET/POST /sandbox/v1/messages. One synthetic user/chat, offset acknowledgement, explicit errors, no external egress, request limits, same-origin checks. Test with go test -race -v ./...; go vet ./...; go build ./cmd/sandbox.
- Task 3: embedded functional Studio with manual control key input, chat read/send and polling; no fake settings. Blue design for logo, marketing and Studio, accessible responsive panels. Keep static website separate; run existing site tests/build.
- Non-goals: React migration, durable database, full polling behavior, webhooks, SDK packaging, verified framework support, Business logic. M0 remains in progress.
- Rollback: discard branch. Review HTTP auth, request limits, UI text escaping, no real Telegram calls. Record evidence and blockers.
