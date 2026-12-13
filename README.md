# TG Sandbox

**Test the bot. Not your real account.**

TG Sandbox is an independent, local-first Telegram Bot API emulator and developer toolkit designed for Python, Node.js, CI and AI-assisted development.

**Status: pre-alpha.** The project foundation and website are available; the emulator, SDK packages and integrations are not released.

- [Product specification](docs/PRODUCT.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Delivery roadmap](docs/ROADMAP.md)
- [Compatibility targets](docs/COMPATIBILITY.md)
- [Agent operating instructions](AGENTS.md)
- [Brand and website](docs/DESIGN.md)
- [Cloudflare Pages deployment](docs/DEPLOYMENT.md)
- [Project status](docs/STATUS.md)

## Local runtime development

An unreleased M0 source slice is under development. See [runtime development](docs/RUNTIME.md) for the local build, bootstrap and supported subset. npm/PyPI packages remain unavailable.

## Preview the website

Requires Node.js 22+ (no dependency installation).

```sh
node --test site/tests/*.test.mjs
node site/build.mjs
python -m http.server 8080 --directory site/dist
```

Open http://localhost:8080. Set SITE_URL to the actual HTTPS production origin when building for deployment.

Independent project; not affiliated with, endorsed by or sponsored by Telegram. The product name is provisional pending trademark clearance. Package names, license and production hostname are pending confirmation.

