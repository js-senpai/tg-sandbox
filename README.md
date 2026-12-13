# TG Sandbox

**Active development:** [canonical handoff](docs/HANDOFF.md) · [release checklist](docs/RELEASE-CHECKLIST.md). Continue on `integration/relay-release`; do not reimplement the runtime on older design branches.

**Test the bot. Not your Telegram account.**

TG Sandbox is an independent, local-first Telegram Bot API emulator and developer toolkit designed for Python, Node.js, CI and AI-assisted development.

**Status: pre-alpha.** The project foundation and an initial source-only runtime slice are available; SDK packages and integrations are not released.

- [Product specification](docs/PRODUCT.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Delivery roadmap](docs/ROADMAP.md)
- [Compatibility targets](docs/COMPATIBILITY.md)
- [Agent operating instructions](AGENTS.md)
- [Brand and website](docs/DESIGN.md)
- [Cloudflare Pages deployment](docs/DEPLOYMENT.md)
- [Project status](docs/STATUS.md)

## Run the local proof of concept

See [local development](docs/LOCAL-DEVELOPMENT.md). Run `go run ./cmd/sandbox`, open the printed Studio URL and use the synthetic control key. The first slice supports one private chat and five Bot API methods, including polling bootstrap, and command updates. Four pinned frameworks passed a limited command-handler roundtrip; see [compatibility](docs/COMPATIBILITY.md).

## Native SDKs (development only)

See [SDK development and packaging guide](docs/SDK.md). Native Node.js and Python wrappers can start and attach to the same Go runtime; platform artifact builds are available in development CI. The packages have not been published.

## Preview the website

Requires Node.js 22+ (no dependency installation).

```sh
node --test site/tests/*.test.mjs
node site/build.mjs
python -m http.server 8080 --directory site/dist
```

Open http://localhost:8080. Set SITE_URL to the actual HTTPS production origin when building for deployment.

Independent project; not affiliated with Telegram. Package names, license and production hostname are pending confirmation.



