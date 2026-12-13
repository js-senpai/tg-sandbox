# Cloudflare Pages

The Relay website is a static build, compatible with Pages or the existing isolated Workers static-assets preview. It needs no runtime secrets, database or dynamic Worker. Never deploy without owner authorization.

1. In Cloudflare Pages connect js-senpai/tg-sandbox, production branch main (or the approved release branch).
2. Root: repository root. Build command: `node site/build.mjs && node site/preflight.mjs --verify`. Output: site/dist. Node version: 22 or newer. Set SITE_URL to the real HTTPS canonical origin; do not invent a domain. The build defaults to noindex without SITE_URL. Preview builds remain noindex when CF_PAGES_BRANCH is not the production branch (main by default, override PRODUCTION_BRANCH).
3. Validate output via node --test site/tests/*.test.mjs, node scripts/check-agents.mjs, and inspect site/dist. Configure a custom domain only if approved. Verify deployed status, redirects, robots, sitemap, canonical, Open Graph, HTML without JS, mobile rendering and accessibility.
4. Review Cloudflare bot/AI crawler controls so intended public crawlers can retrieve docs. robots.txt alone does not override edge restrictions; no guarantee of indexing or model citations. llms.txt is optional guidance, not a search ranking factor.
5. No deployment or package publication is authorized by this guide. Roll back through Cloudflare's deployment history if needed.

Reference: https://developers.cloudflare.com/pages/configuration/build-configuration/ ; https://developers.cloudflare.com/pages/framework-guides/deploy-anything/ ; https://developers.google.com/search/docs/fundamentals/ai-optimization-guide .

## Discovery contract
- Set `SITE_URL` only to the approved canonical HTTPS origin. Cloudflare Pages/Workers CI builds with a missing branch or a non-production branch are noindex; preview responses must preserve X-Robots-Tag. Production includes self-canonical URLs, sitemap, social metadata and non-executable JSON-LD (WebSite, WebPage, SoftwareSourceCode, breadcrumbs); no fabricated release, offers, reviews or rich-result promise.
- `/llms.txt` indexes public documentation; `/llms-full.txt` provides a plain-text consolidated guide with pinned framework evidence, limits and source links. Both remain crawlable for public documentation, not a guarantee of AI discoverability. Keep source and public claims synchronized.
- `_headers` applies a same-origin local module/no-connect CSP, no framing and no device permissions, plus plain-text content types and 404 noindex. Verify headers on the eventual approved Pages deployment; local browser fixture does not emulate edge header application.

## Offline release preflight
Run `node site/preflight.mjs` on Node 22 to build four isolated modes twice (production, preview, unconfigured, missing branch), validate exact output paths and content, local links/fragments, security metadata and byte budgets, and compare SHA-256 digests. The production case uses reserved example.com only inside a temporary directory that is deleted; it is not a deployment artifact. `node site/build.mjs && node site/preflight.mjs --verify` checks the actual site/dist build with the same environment. CI runs both. The allowlist excludes runtime, database, credentials, binaries, SDK archives, symlinks, arbitrary executable scripts and inline event handlers. Only the exact home motion module and its committed static assets are allowed; documentation is server-rendered. It does not certify arbitrary HTML safety or Cloudflare edge behavior.

After owner approval, set the actual canonical domain and production branch, ensure preview build controls match, and verify real HTTP responses including missing-route 404 status, redirects, response headers, canonical, sitemap and crawler access. Pages uses URL-pattern header rules; do not assume the /404.html rule applies to every missing URL (the 404 document itself has noindex). No live deployment is performed by preflight.
