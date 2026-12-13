# Current project state

Last updated: 2026-12-12

- Foundation commit: c46498b79196a82749a4b07f9fdb984e599cefcc (53 files).
- GitHub Actions run [48973451934](https://github.com/js-senpai/tg-sandbox/actions/runs/48973451934): success. Agent roster parity: seven roles across four hosts. Website tests: 3 passed, 0 failed. Static build: four pages; default build is intentionally noindex. Production-origin and preview builds exercised by tests.
- English product/architecture/roadmap, agent operating instructions, original SVG logo and public website source are present.
- Visual browser review, screen-reader/accessibility audit, and host-specific agent loading/delegation smoke tests remain pending. Local repository clone was blocked by DNS in the authoring environment. Independent agents were not invoked during foundation creation.
- Runtime, SDKs, adapters, MCP, scenario engine and Studio are not implemented. All compatibility targets are unverified.
- No npm/PyPI publication or Cloudflare deployment performed.
- Pending owner decisions: license, final package names, canonical production hostname, brand approval and release approval.
- Next: visual review and host smoke tests, then execute M0 vertical slice. Do not mark a milestone done solely from this document.

Use git log and CHANGELOG.md for history. Update this file with baseline/head, commands and outcomes after meaningful tasks.

## Proposed premium landing — 2026-12-13

- Branch `design/premium-landing-scroll`: blue visual refresh, expanded English presentation, CSS-only scroll-linked illustrations, responsive shared styling and regression assertion. Product implementation status is unchanged.
- Superdesign CLI could not resolve npm registry; direct source authoring via GitHub. No visual browser test, independent QA or local red/green execution completed in the authoring environment. CI and manual cross-browser review must be checked before merge.
- Execution plan: [premium landing](plans/2026-12-13-premium-landing.md). No production deployment.

## Traceframe and scenario illustration (2026-12-13)
- Independently authored SVG, neutral headline, non-affiliation statement, preliminary brand review and CSS-only interactive three-fixture illustration proposed in PR #3.
- Superdesign npm preflight and Git clone blocked by DNS. Logo raster visually reviewed; full repository tests and browser QA not yet verified. Trademark clearance remains open.

## Product storytelling iteration — 2026-12-13
- Proposed native-disclosure Studio tour, illustrative Python/Node.js integration comparison, MCP control-flow scene and FAQ. Shared navigation and 404 updated. No runtime or SDK implementation implied.
- Added static regression checks in `site/tests/product-tour.test.mjs`. CI results and browser QA to be verified; no independent review or local test run claimed.

Verification: test-first commit `c3e7254` [red CI](https://github.com/js-senpai/tg-sandbox/actions/runs/49114093408): 6 passed, 3 failed (new assertions), exit 1. Implementation `d8a7347` [green CI](https://github.com/js-senpai/tg-sandbox/actions/runs/49114252561): `node scripts/check-agents.mjs` exit 0; `node --test site/tests/*.test.mjs` 9 passed, 0 failed, exit 0; `node site/build.mjs` exit 0, 4 pages, default noindex. Visual/browser and independent accessibility review remain pending. No release or merge.

## Product Experience / Worker preview
- Browser-only synthetic callback, business permission and retry demonstration; optional first-party module, no real API calls. Existing static content remains available. Worker asset configuration uses the existing GitHub-connected `tg-sandbox` Worker and preview branches; production is not changed.
- Red CI: [49118165776](https://github.com/js-senpai/tg-sandbox/actions/runs/49118165776), 9 passed / 3 failed (new tests), exit 1. Implementation CI, Worker preview and browser QA pending. No independent reviewer available.

Verification: implementation commit `257a63f` [GitHub Actions run 49118373112](https://github.com/js-senpai/tg-sandbox/actions/runs/49118373112) succeeded: agent configuration parity, `node --test site/tests/*.test.mjs` 12 passed / 0 failed, and `node site/build.mjs` 4 pages, default noindex. No local clone (DNS blocked). Cloudflare Git preview build lookup returned 404 for the created isolated Preview; scoped legacy build-trigger creation returned 400 and did not create a trigger. Direct deployment to the isolated Preview succeeded with a standalone shell containing the exact committed Product Experience markup, CSS, model and controller (not the full landing). Deployment `dc7cf498-2ddb-450e-bf6d-5341c732d5c1`, [preview](https://design-premium-landing-scroll-tg-sandbox.freelancelab-com-ua.workers.dev/). Enabled Worker preview URLs only, preserving production workers.dev disabled. HTTP access from the authoring web tool could not be verified; browser interaction/visual QA and automated branch builds remain pending. No main change, production deployment or paid service added.

## Fieldwork full redesign
- Owner requested replacement of logo and complete motion-led product presentation. New Foldline SVG, editorial paper/cobalt design, new full home composition, interactive chapter director, revised laboratory/Studio, SDK selector, architecture and MCP diagrams, roadmap and FAQ. Docs share identity. Runtime remains planned.
- Red CI: [49119288326](https://github.com/js-senpai/tg-sandbox/actions/runs/49119288326), 12 passed / 2 new tests failed, exit 1. Implementation verification and full preview pending. No independent reviewer; no production deploy.

- Initial Fieldwork browser CI [49119897394](https://github.com/js-senpai/tg-sandbox/actions/runs/49119897394): 13/13 node tests, build and actual headless Chrome smoke passed; reviewed desktop hero, scroll act and mobile screenshots from the downloaded artifact. Tight display tracking and mobile GitHub link wrap were found and corrected, added secondary section motion. Final rerun pending.

Final visual refinement `d51014d` [CI run 49120132953](https://github.com/js-senpai/tg-sandbox/actions/runs/49120132953): agent parity exit 0; `node --test site/tests/*.test.mjs` 13 passed, 0 failed; `node site/build.mjs` four pages default noindex; `node site/tests/browser-smoke.mjs` passed actual headless Chromium at 1440, 390, 320 widths, all three scroll stages, callback, denied/allowed permission, reset, SDK/Studio interaction, reduced motion and docs; no uncaught exceptions. Downloaded browser artifact `16679030586` and visually reviewed final desktop/mobile hero, Studio and scenario inspector. All 4 pages, assets, 404, robots and llms included in direct isolated Cloudflare preview built from repository content; deployment `0704c369-9644-4a48-900b-47952bfc874c` [preview](https://0704c369-tg-sandbox.freelancelab-com-ua.workers.dev/) confirmed by Cloudflare API. Direct preview delivery is not the automatic Git build; external HTTP fetch unavailable in the authoring environment, cross-browser/accessibility audit and trademark clearance still pending. Production workers.dev remains disabled; no main merge or production deployment. No independent reviewer.

## Relay motion design
Owner requested Remix-quality visual storytelling with unique logo. Replaced the hero and Fieldwork visual system with Relay Gate and continuous original 3D particle morph. Prior fixture model and planned feature status unchanged. Red CI: 49120552787, 13 pass, 2 expected new failures. Green, browser and preview verification pending. No independent reviewer or legal clearance.

Initial Relay green [49120874984](https://github.com/js-senpai/tg-sandbox/actions/runs/49120874984): 15/15 Node tests, four-page build and browser smoke passed. Actual screenshot review found SVG fallback visible behind particles (SVG hidden property did not reflect). Fixed via attribute and added browser regression; refined headline and particle brightness, easing and initial pose. Final verification pending.

Final Relay refinement `12c442d` [CI 49121055340](https://github.com/js-senpai/tg-sandbox/actions/runs/49121055340): `node scripts/check-agents.mjs`, `node --test site/tests/*.test.mjs` (15 passed, 0 failed), `node site/build.mjs` (4 pages, default noindex), `node site/tests/browser-smoke.mjs` all exit 0. Browser confirmed WebGL renderer, hidden fallback, continuous scroll progress and three narrative stages, callback/permission/reset, SDK/Studio controls, reduced-motion static mode, docs and 1440/390/320 widths. Reviewed downloaded screenshots from artifact 16679225951, including final hero and intermediate morph. Full four-page site packaged from repository sources in direct isolated Cloudflare preview `df4bdd44-f640-4101-95a0-330de62cbfd1`, [preview](https://df4bdd44-tg-sandbox.freelancelab-com-ua.workers.dev/), confirmed by Cloudflare API with matching commit. Production workers.dev disabled; no merge or production deployment. External HTTP fetch unavailable in authoring environment; auto-Git preview association remains unresolved. Safari/Firefox, real-device GPU performance, accessibility audit and trademark clearance remain pending. No independent reviewer.

## Scroll-led product walkthrough
Replaced the rejected product block with a four-step local Bot API story: configure endpoint, send virtual event, inspect handler reply, assert/replay. A sticky conceptual workspace presents app configuration, virtual chat, ordered API trace and expected result. Manual fixture lab remains optional, no cube topology. No runtime execution. Red CI [49121572503](https://github.com/js-senpai/tg-sandbox/actions/runs/49121572503): 15 passed, 2 expected failures. Implementation/browser/preview verification pending.

## Product walkthrough refinement
Removed owner-rejected manual scenario panel and duplicate controls. Negative fixtures are briefly described within replay chapter; existing deterministic fixture model retained and tested, not exposed as a second demo. Red CI 49122618411: 17 passed, 1 expected failure. Final green, browser and preview verification pending. No independent review or production changes.

Final removal commit `072d25e`: [CI 49122709069](https://github.com/js-senpai/tg-sandbox/actions/runs/49122709069) succeeded. Agent parity, 18/18 Node tests, four-page default-noindex build and Chrome smoke all exited 0. Browser confirmed WebGL, four reversible walkthrough stages, absence of duplicate lab, reduced motion, SDK/Studio controls and 1440/390/320 widths. Direct isolated preview [6e44a282](https://6e44a282-tg-sandbox.freelancelab-com-ua.workers.dev/) deployment confirmed by Cloudflare API, not automatic Git build. External HTTP and independent visual review remain unverified; no production deployment or main merge.

## Documentation portal
13 static English documentation routes (overview, language-specific installation/integration, first test, features, Studio, Business, testing/CI/MCP, API, security and troubleshooting). Native navigation and mobile disclosure, no required JS. Actual package install instructions intentionally withheld: runtime/SDKs not released. Framework examples use documented options but are not tested against TG Sandbox. Red CI 49123134837: 18 pass, 1 expected failure. Verification pending.

Final docs commit `daaa938`: [CI 49123504192](https://github.com/js-senpai/tg-sandbox/actions/runs/49123504192) succeeded: agent parity, 20/20 Node tests, 16-page default-noindex build and Chrome smoke all exited 0. Verified all 13 docs routes, no horizontal overflow at 320px, desktop sidebar and TOC visibility, Node/Python navigation and mobile menu disclosure; existing landing smoke passed. Direct isolated Cloudflare preview [3b779319](https://3b779319-tg-sandbox.freelancelab-com-ua.workers.dev/docs/) confirmed by Cloudflare deployment API; this is not an automatic Git build. Framework examples are based on linked upstream references, not TG Sandbox integration test evidence. External HTTP, independent visual review and cross-browser audit remain unverified. No main merge or production deployment.

## M0 runtime vertical slice
Added Go 1.27.5 source runtime: local-only health, synthetic getMe, short getUpdates, plain-text sendMessage, authenticated injection/history, bounded in-memory state and private bootstrap manifest. No release, SDK, persistence or verified framework support. Website assets unchanged. CI verification pending. No independent review.

Verification for `4b26f94`: [red CI 49124018421](https://github.com/js-senpai/tg-sandbox/actions/runs/49124018421) failed before implementation (undefined Server/New). [Green runtime CI 49124204639](https://github.com/js-senpai/tg-sandbox/actions/runs/49124204639) used Go 1.27.5 on Linux amd64; `go test -v ./...` passed 9 tests across 2 packages, `go test -race ./...`, `go vet ./...` and `go build ./cmd/sandbox` all exited 0. Tests covered real loopback startup/shutdown, manifest permissions/no overwrite, bot identity, message round trip, offset acknowledgement, instance isolation, browser/host rejection, JSON/query/form validation and concurrent capacity. [Foundation CI 49124204638](https://github.com/js-senpai/tg-sandbox/actions/runs/49124204638) passed 20/20 Node tests, 16-page build, browser smoke and agent parity. Diff against baseline confirms zero site file changes. No Cloudflare deployment or main merge. M0 remains incomplete: long polling, richer update filters/blocked-bot state, compatibility registry, real framework tests, native SDK lifecycle and packaging are pending. No independent review, Windows/macOS runtime verification, security audit or package publication. Go formatting gate not yet added. No verified Telegram parity claim.
