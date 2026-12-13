# Local runtime development (M0, unreleased)

The source-only M0 slice exposes a deliberately narrow in-memory fixture, not full Telegram compatibility. No npm or PyPI package exists. Requires pinned Go 1.27.5; CI uses the same toolchain. Build with `go build ./cmd/sandbox` and test with `go test ./...`, `go test -race ./...`, `go vet ./...`.

Run `go run ./cmd/sandbox -bootstrap-file /path/to/new/private-directory/bootstrap.json`. The default listener is 127.0.0.1 on a dynamically allocated port. Choose a new file in a directory you own; the server refuses overwrites and writes mode 0600 on Unix. The JSON file includes the loopback URL, synthetic bot token, separate control token, chat ID 100 and protocol version 1. Treat credentials as local secrets; do not commit or log them. The file persists after exit and must be removed by the caller. Windows ACLs have not been verified.

## Implemented subset

| Interface | Behavior |
|---|---|
| GET /health | Ready / protocol version |
| GET or POST /bot{token}/getMe | Synthetic bot |
| GET or POST /bot{token}/getUpdates | Short polling, nonnegative offset, limit 1–100, timeout 0, message-only updates; acknowledgement removes older updates |
| GET or POST /bot{token}/sendMessage | Plain text, chat 100; stored in history without incoming update |
| POST /sandbox/v1/messages | Bearer-authenticated synthetic incoming message, JSON text |
| GET /sandbox/v1/history | Bearer-authenticated ordered history |

Query, JSON and URL-encoded requests supported for the implemented parameters. Explicit errors for unknown tokens, methods, parameters and invalid chat IDs. One bot/chat per process; no persistence, negative offset, long polling, multipart, webhooks, rich entities, blocked-bot simulation or framework parity yet. Fixed fixture epoch and monotonic IDs. Up to 1000 total messages per environment; body limit 64 KiB. Separate instances isolate state. No browser origins, non-loopback hosts, outbound network clients or production fallback. This is not an externally exposed service or security-audited runtime.

The next slice adds polling contracts, blocked state and a capability registry, then real framework fixtures and SDK lifecycle. See [roadmap](ROADMAP.md).
