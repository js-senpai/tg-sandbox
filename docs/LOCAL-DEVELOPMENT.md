# Local development — M0 slice

This is an unreleased in-memory proof of concept. Requires Go 1.23+. From source:

```sh
go run ./cmd/sandbox
```

Open the printed Studio URL; enter the printed **synthetic control key** into Studio. The key stays in page memory. Send /start. With a second terminal use the printed bot token, not a production token:

```sh
curl -X POST "http://127.0.0.1:7777/bot<SYNTHETIC_TOKEN>/getUpdates" -H 'Content-Type: application/json' -d '{}'
curl -X POST "http://127.0.0.1:7777/bot<SYNTHETIC_TOKEN>/sendMessage" -H 'Content-Type: application/json' -d '{"chat_id":100001,"text":"Hello!"}'
```

The Studio displays the actual stored reply. No automatic bot response is fabricated. The runtime supports getMe, immediate getUpdates (nonnegative offset/limit), text-only sendMessage and authenticated control message endpoints; unsupported methods and parameters fail explicitly. One private chat, bounded in-memory messages; no persistence, long polling, callback, file, webhook, business or framework support yet. Bind is loopback only. Use separate processes for independent environments. Terminal credentials are local and ephemeral; do not share logs.

```sh
go test -race -v ./...
go vet ./...
go build ./cmd/sandbox
```

The embedded Studio uses plain HTML/CSS/JS for the initial vertical slice; React remains the target for the expanded Studio. The public Pages build remains separate.
