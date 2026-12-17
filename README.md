# TG Sandbox

[Website](https://tg-sandbox.pages.dev/) · [Documentation](https://tg-sandbox.pages.dev/docs/) · [Source preview v0.1.0-rc.1](https://github.com/js-senpai/tg-sandbox/releases/tag/v0.1.0-rc.1) · [Compatibility](docs/COMPATIBILITY.md)

**Test the bot. Not your Telegram account.**

TG Sandbox is an independent, local-first Telegram Bot API emulator and developer toolkit designed for Python, Node.js, CI and AI-assisted development.

**Status: public source-only release candidate v0.1.0-rc.1.** Build the local Go runtime and use the Node.js or Python SDK from source. [PyPI RC1](https://pypi.org/project/tg-sandbox/0.1.0rc1/) public download and SHA-256 verified; npm RC1 staged for owner approval ([release workflow](https://github.com/js-senpai/tg-sandbox/actions/runs/50045462654)). Public installation verification is pending. No precompiled binaries are distributed. See [release checklist](docs/RELEASE-CHECKLIST.md) for remaining distribution gates.

- [Product specification](docs/PRODUCT.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Delivery roadmap](docs/ROADMAP.md)
- [Compatibility targets](docs/COMPATIBILITY.md)
- [Agent operating instructions](AGENTS.md)
- [Brand and website](docs/DESIGN.md)
- [Cloudflare Pages deployment](docs/DEPLOYMENT.md)
- [Project status](docs/STATUS.md)

## Run the local development runtime

Use Go 1.27.5 or a newer supported security-patched toolchain. Initial dependency downloads may require internet access.

```sh
git clone --branch v0.1.0-rc.1 https://github.com/js-senpai/tg-sandbox.git
cd tg-sandbox
go run ./cmd/sandbox
```

Open the printed local Studio URL and use the synthetic control key. See [local development](docs/LOCAL-DEVELOPMENT.md). The runtime supports multiple synthetic bots and chats, polling, selected local webhook delivery, message and media fixtures, and test automation. Four pinned frameworks passed the documented integration scenarios on Linux; see [compatibility](docs/COMPATIBILITY.md) for exact scope. No full Telegram or MTProto compatibility is claimed.

## Node.js and Python source SDKs

See [SDK development and packaging guide](docs/SDK.md). Native Node.js and Python wrappers can start and attach to the same Go runtime; platform packages are built and tested on CI runners; only SDK hash manifests are retained. Build the runtime locally and use the source SDKs. See [source release preparation](docs/SOURCE-RELEASE.md). The exact source-wrapper candidates passed [three-platform build and offline installation tests](https://github.com/js-senpai/tg-sandbox/actions/runs/50045462654). They require a separately built Go runtime. The first PyPI upload succeeded and its public wheel hash was independently verified; npm staging awaits approval; do not repeat the initial upload. See [maintainer publishing setup](docs/REGISTRY-PUBLISHING.md) for verification and next steps.

## Preview the website

Requires Node.js 22+ (no dependency installation).

```sh
node --test site/tests/*.test.mjs
node site/build.mjs
python -m http.server 8080 --directory site/dist
```

Open http://localhost:8080. Set SITE_URL to the actual HTTPS production origin when building for deployment.

Independent project; not affiliated with Telegram. Original project code is licensed under [Apache License 2.0](LICENSE). Third-party components retain their own licenses; public native redistribution remains gated as described in the [release checklist](docs/RELEASE-CHECKLIST.md). See the [brand policy](docs/TRADEMARKS.md). The intended registry name is tg-sandbox; npm public-version availability is not yet verified. See [registry release plan](docs/plans/2026-12-16-registry-release.md) and [agent handoff](docs/HANDOFF.md).



