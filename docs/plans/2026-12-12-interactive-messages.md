# M1 interactive message slice
Baseline 29d1ac731f18b3dd6d375e4e24f70b6a899ed053; functionality first, no visual changes. Work independently from M0 lifecycle verification; if M0 fails, keep it open.
- RED: tests for strict callback-only inline keyboards on sendMessage, authenticated click by message ID and row/column, real callback_query Update, answerCallbackQuery and observable answer state. Reject malformed/unsupported markup, unknown callbacks and invalid coordinates. Verify sticky filter for both supported update types.
- GREEN: preserve existing message wire shape; callback-only Update must omit message. Bounded memory and unique callback IDs per process. Support JSON and form JSON markup; no URL/web app buttons, inline mode, reply keyboards, edits, expiry or full Telegram parity yet. Callback click is an explicit synthetic user action, not arbitrary data injection.
- SDK methods clickButton/click_button and callbacks for automated tests. Test through compiled runtime in both SDK suites. No design changes or deployment.
- Run go test -race, vet, build, process smoke, framework integration, SDK and artifact tests. Record exact CI outcomes, no full compatibility claim. Independent QA unavailable; draft PR only.

## Evidence
- RED 34eaaee96dd3b6af06364550a92827c9c936605b, run 48976366371: two new tests failed, existing seven passed.
- GREEN 8fc89a9ef4047fe3834f9388cd74beb213cf6ad0, run 48976458276: nine Go tests passed (race), vet/build/process smoke succeeded.
- 22bb49f63ae4d48d9220007581de2514f92e3c0f, run 48976572190: four actual native framework polling + callback roundtrips passed. 48976572299: 18 SDK test executions passed across three hosts. 48976572183 runtime and 48976572185 foundation passed. Packaging 48976572204 at handoff: package (windows-latest): success; package (macos-latest): success; package (ubuntu-latest): success.
- Self-review only; independent QA, upstream contract tests and browser interaction not performed. No design or publication changes. Next domain/state refactor and SQLite.
