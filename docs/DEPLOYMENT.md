# Cloudflare Pages

This static website needs no Workers, database, runtime secrets or paid infrastructure.

1. In Cloudflare Pages connect js-senpai/tg-sandbox, production branch main (or the approved release branch).
2. Root: repository root. Build command: node site/build.mjs. Output: site/dist. Node version: 22 or newer. Set SITE_URL to the real HTTPS canonical origin; do not invent a domain. The build defaults to noindex without SITE_URL. Preview builds remain noindex when CF_PAGES_BRANCH is not the production branch (main by default, override PRODUCTION_BRANCH).
3. Validate output via node --test site/tests/*.test.mjs, node scripts/check-agents.mjs, and inspect site/dist. Configure a custom domain only if approved. Verify deployed status, redirects, robots, sitemap, canonical, Open Graph, HTML without JS, mobile rendering and accessibility.
4. Review Cloudflare bot/AI crawler controls so intended public crawlers can retrieve docs. robots.txt alone does not override edge restrictions; no guarantee of indexing or model citations. llms.txt is optional guidance, not a search ranking factor.
5. No deployment or package publication is authorized by this guide. Roll back through Cloudflare's deployment history if needed.

Reference: https://developers.cloudflare.com/pages/configuration/build-configuration/ ; https://developers.cloudflare.com/pages/framework-guides/deploy-anything/ ; https://developers.google.com/search/docs/fundamentals/ai-optimization-guide .


## Existing Cloudflare Worker preview (2026-12-13)
The owner connected `js-senpai/tg-sandbox` to the existing Worker `tg-sandbox`, with main as production and non-production Previews enabled. Use the repository Wrangler static-assets configuration, build command `node site/build.mjs`, and `npx wrangler preview` on the design branch. The Worker serves only generated site/dist assets, not the local runtime. `WORKERS_CI_BRANCH` is respected for noindex. Do not deploy main or change production configuration as part of preview review. Verify the returned Preview URL and actual content before sharing it.

Preview URL access was enabled separately from production workers.dev access. The initial standalone direct Preview is a review artifact, not proof that Git-driven builds work. Recheck Git trigger and Preview build association before relying on automatic updates.
