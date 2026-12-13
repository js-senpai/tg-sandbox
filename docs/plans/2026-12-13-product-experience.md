# Product Experience implementation plan

Baseline: `ac66098e6713d8c4823fea4859cf31a10a76250f` (PR #3).
Goal: an editorial, motion-led product laboratory inside the static landing. No backend, production account, runtime, SDK or real API calls. No paid dependencies.
Scope: test-first deterministic browser-only scenario model, progressive local JS enhancement, static semantic fallback, original SVG signal map, local CSS motion, Worker static preview config for existing Git integration. No main merge or production deploy.

Acceptance: callback, business allow/deny, retry scenarios; run/reset, stepwise trace, explicit synthetic outcomes; responsive at 320px+, native buttons/select, live status, reduced motion; content visible without JS. Existing no-script assertions intentionally evolve to allow exactly one first-party module on the home page; docs remain script-free. Build copies assets, keeps noindex defaults, Worker non-production branch guard. All original narrative and FAQ preserved. Test `node --test site/tests/*.test.mjs`, agent parity and static build, inspect Cloudflare preview for actual URL. Independent review not available in this session. Rollback: revert feature commits, no production changes.
Tasks: 1. Add regression test and verify red. 2. Implement model, markup, styles and DOM controller; adjust script policy assertions without dropping crawlability. 3. Add Worker config and document preview. 4. Verify CI, preview and report remaining browser QA.

Red evidence: [49118165776](https://github.com/js-senpai/tg-sandbox/actions/runs/49118165776), 9 passed, 3 new failures (missing markup, model, Worker config), exit 1. Implementation authored; verify green and preview.
