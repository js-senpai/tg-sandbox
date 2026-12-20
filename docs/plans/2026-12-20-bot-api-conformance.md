# Bot API conformance work

Baseline e538730 with existing local behavior corrections. Official reference https://core.telegram.org/bots/api (10.5 as retrieved).

Goal is executable conformance for all documented methods, objects and updates across both engines. Node and Python specialists own their respective engines. QA owns independent shared contracts. Team Lead owns additional message methods, integration and evidence.

Start with formatting, Business editing, message actions, forwarding, copying, contacts and locations. Inventory remaining methods and update types against the official specification. Implement and verify in successive groups. Preserve loopback isolation and synthetic credentials. Owner subsequently authorized merging and publishing both SDKs.

Acceptance requires matching documented behavior, negative cases, state transitions, persistence and cross-engine tests for each method. Explicitly record unsupported capabilities and unresolved discrepancies. Run language suites, shared contracts, framework integration and independent review. Rollback scoped changes if necessary.

## Release verification

Local Node 55/55, Python 64/64, shared contracts 48/48 per engine and site 41/41 passed. The documented method inventory contains 194 methods; 65 are recognized and 129 remain unrecognized. Full conformance and live Telegram equivalence remain open. Publish only with these limits documented.

PR #27 merged at `e38a3e27d371305ddec3b74cdd62b57c4265f0bf`. [Release run](https://github.com/js-senpai/tg-sandbox/actions/runs/50674741105) published and verified both 0.3.0 packages. Hosted parity passed 49/49 scenarios and 47/47 validation checks.
