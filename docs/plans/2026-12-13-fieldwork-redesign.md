# Fieldwork — full visual identity and motion redesign

Baseline: a1f8c5e04c64b19bfd7aed3095bf65b4dfea598e; design/premium-landing-scroll, PR #3. Owner rejected previous design and requests complete replacement, including logo and scroll-led product presentation.

Goal: distinctive editorial product story, not a dashboard-card template. Art direction: warm paper, carbon ink, electric cobalt, custom Foldline identity and vector signal instrument. Motion is explanatory: align a fixture, route an event, inspect an outcome; cinematic sticky scene with scroll-driven stage changes, moving geometry and a visible progress track. Separate interactive browser-only lab; no real Bot API requests. Distinct editorial scenes for capabilities, shared architecture, SDK targets, MCP, development status and FAQ. English semantic HTML; original logo; no external assets, packages or fake evidence. Docs get matching shared styling. Preserve deployment noindex, metadata, sitemap, docs, actual fixture behaviors and keyboard controls. No main merge/production deploy or paid services.

Tasks:
- Add new design acceptance tests before implementation; observe CI red.
- Replace landing composition, shared stylesheet and mark; implement progressive scroll director with static fallback and reduced motion. Update older design-specific tests to assert equivalent new narrative, safety, access and assets; retain model and preview tests.
- Run agent parity, static tests and build; check actual rendered content, browser interaction and mobile layout where available.
- Publish full isolated preview using existing Worker Preview only. Existing Git build association failed; if still unavailable use direct standalone preview of the generated site, label it. No independent reviewer available; no claim of trademark clearance.
Rollback: revert feature commits and prior isolated preview deployment; main remains unchanged.

Red evidence: [49119288326](https://github.com/js-senpai/tg-sandbox/actions/runs/49119288326), 12 passed, 2 failed (new design markers and missing model), exit 1. New landing and assets authored; verify green, browser and full preview.

First green run [49119897394](https://github.com/js-senpai/tg-sandbox/actions/runs/49119897394): 13 tests passed; real Chrome verified three scroll stages, callback and permission fixture, reset, SDK selection, Studio disclosure, reduced motion and 320/390 widths. Reviewed actual screenshots; corrected display tracking and mobile navigation. Final browser rerun required.
