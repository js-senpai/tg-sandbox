# Premium landing refresh

Baseline main: `8f97985bf7472ea435ad767cf467224c454ac559`.

Goal: make the public site a premium blue technical product narrative without claiming unreleased features. Scope: static website, original logo recolor, CSS motion, shared page styling, English marketing copy and site regression tests. Non-goals: runtime, Studio implementation, package publication, production deployment.

Acceptance: semantic crawlable English HTML, one H1 per page, truthful pre-alpha labels, original brand, no required JavaScript, no external assets, responsive grid, reduced-motion/static fallback, retained canonical/robots/sitemap/llms behavior. Scroll scenes: layered concept console, scenario pipeline, architecture diagram and use-case reveals. Browser QA must verify narrow screens, keyboard navigation, reduced motion, scroll behavior and contrast before merge.

Sequence: add content/visuals and test assertions; build and run `node --test site/tests/*.test.mjs`, `node site/build.mjs`, `node scripts/check-agents.mjs`; inspect PR diff and CI. Roll back by closing unmerged PR or reverting the scoped commit. No production action.

Decision: CSS scroll-driven motion behind feature/media queries preserves the no-JS contract. Superdesign CLI preflight failed resolving npm registry in the execution container; direct source design is independent of Superdesign. No independent specialist available; visual QA and red/green execution pending.

Progress: source redesign and static regression assertion authored on feature branch. CI and visual QA pending. No deployment or merge.

Follow-up: replace logo with Traceframe, neutralize headline, document preliminary IP review, add native-radio illustrative scenario selector with static HTML and keyboard focus. Source assertions added; no release or clearance claim.

## Product storytelling iteration

Base: fd88481b1e6292c0a3c4a5e9b9a88b614ee3e88e. Add a navigable Studio concept with three native details panels, SDK integration sequences (illustrative configuration, not released SDK syntax), an MCP agent loop with a scroll-linked signal, and FAQ. Update shared navigation and 404. Keep all content static, no external assets or JS; no runtime calls. Add source/build assertions first; CI red/green where observable. Browser acceptance: keyboard traversal, narrow layout, disclosure operation, timeline fallback, reduced motion, no clipping and legible code panels. Independent review and local execution unavailable in this session unless separately evidenced.

Implementation: Studio, integrations, MCP and FAQ sections authored as static HTML/CSS; added current-page navigation and styled 404. Verify CI and browser accessibility before merge.

Verification: test-first commit `c3e7254` [red CI](https://github.com/js-senpai/tg-sandbox/actions/runs/49114093408): 6 passed, 3 failed (new assertions), exit 1. Implementation `d8a7347` [green CI](https://github.com/js-senpai/tg-sandbox/actions/runs/49114252561): `node scripts/check-agents.mjs` exit 0; `node --test site/tests/*.test.mjs` 9 passed, 0 failed, exit 0; `node site/build.mjs` exit 0, 4 pages, default noindex. Visual/browser and independent accessibility review remain pending. No release or merge.
