# Scroll-led product walkthrough

Baseline: 1e91aebdf1fc4ce6f96d1b5bbc9977546eae6212; PR #3. Owner rejects "A sandbox you can experiment with." Replace that block only; keep Relay identity and remaining sections.

Goal: show what the planned product does without a click. Four scroll chapters (connect a bot, create a virtual event, inspect a reply, assert/replay). One pinned illustrative workspace shows endpoint routing, conversation, Bot API method trace and expected outcome. No real execution, tokens, network calls or verified support claims. Use native scroll and frame-coalesced updates; reversible, progressive, reduced-motion static state. At narrow widths keep the visual readable and ensure narrative is not obscured. Preserve optional manual scenario testing with existing deterministic model and IDs; remove the redundant geometric topology. English semantic HTML, no additional dependency. Keep noindex, no production deploy.
Acceptance: four named phases, a static completed example without JS, actual scroll moves state forward/backward, current stage marker and matching trace, no horizontal overflow, manual callback/rights/retry behavior still works. Test red then green; browser smoke and screenshot review. Existing preview branch only; no independent reviewer. Rollback via revert and prior isolated preview.

Red: CI 49121572503, 15 pass, 2 fail (missing new block and stage model). Implemented new scroll scene and optional manual lab; added forward/reverse browser checks. Green pending.

Owner feedback: remove the optional manual laboratory headed “What if the reply is blocked?”. Preserve the four scroll chapters; briefly introduce planned negative fixtures within the existing replay scene, not a second dashboard. Remove manual homepage controls and controller code, retain deterministic fixture unit tests. Verify no duplication, no JS static completed state, scroll/reduced motion and docs. Update the isolated preview only.

Removal red CI 49122618411: 17 passed, 1 failed as expected. Removed duplicate manual dashboard and browser entry controller; retained fixture model and its unit tests; added concise negative-fixture explanation to replay chapter. Existing public tour and native SDK/Studio controls remain. Browser verification pending.
