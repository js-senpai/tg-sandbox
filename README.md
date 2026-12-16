# TG Sandbox

**Active development:** [canonical handoff](docs/HANDOFF.md) · [release checklist](docs/RELEASE-CHECKLIST.md). Continue on `integration/relay-release`; do not reimplement the runtime on older design branches.

**Test the bot. Not your Telegram account.**

TG Sandbox is an independent, local-first Telegram Bot API emulator and developer toolkit designed for Python, Node.js, CI and AI-assisted development.

**Status: pre-alpha.** The local runtime, source SDKs and documented integration fixtures are implemented; native development artifacts are tested in CI but not published. See [RC1 readiness](docs/RC1-READINESS.md) for verified evidence and open release gates.

- [Product specification](docs/PRODUCT.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Delivery roadmap](docs/ROADMAP.md)
- [Compatibility targets](docs/COMPATIBILITY.md)
- [Agent operating instructions](AGENTS.md)
- [Brand and website](docs/DESIGN.md)
- [Cloudflare Pages deployment](docs/DEPLOYMENT.md)
- [Project status](docs/STATUS.md)

## Run the local development runtime

See [local development](docs/LOCAL-DEVELOPMENT.md). Run `go run ./cmd/sandbox`, open the printed Studio URL and use the synthetic control key. The runtime supports multiple synthetic bots and chats, polling, selected local webhook delivery, message and media fixtures, and test automation. Four pinned frameworks passed the documented integration scenarios on Linux; see [compatibility](docs/COMPATIBILITY.md) for exact scope. No full Telegram or MTProto compatibility is claimed.

## Native SDKs (development only)

See [SDK development and packaging guide](docs/SDK.md). Native Node.js and Python wrappers can start and attach to the same Go runtime; platform packages are built and tested on CI runners; only SDK hash manifests are retained. Build the runtime locally and use the source SDKs. See [source release preparation](docs/SOURCE-RELEASE.md). The packages have not been published.

## Preview the website

Requires Node.js 22+ (no dependency installation).

```sh
node --test site/tests/*.test.mjs
node site/build.mjs
python -m http.server 8080 --directory site/dist
```

Open http://localhost:8080. Set SITE_URL to the actual HTTPS production origin when building for deployment.

Independent project; not affiliated with Telegram. Original project code is licensed under [Apache License 2.0](LICENSE). Third-party components retain their own licenses; public native redistribution remains gated as described in the [release checklist](docs/RELEASE-CHECKLIST.md). See the [brand policy](docs/TRADEMARKS.md). Package names and production hostname are provisional.



