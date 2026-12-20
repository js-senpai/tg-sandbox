# Bot API conformance work

Baseline e538730 with existing local behavior corrections. Official reference https://core.telegram.org/bots/api (10.5 as retrieved).

Goal is executable conformance for all documented methods, objects and updates across both engines. Node and Python specialists own their respective engines. QA owns independent shared contracts. Team Lead owns additional message methods, integration and evidence.

Start with formatting, Business editing, message actions, forwarding, copying, contacts and locations. Inventory remaining methods and update types against the official specification. Implement and verify in successive groups. Preserve loopback isolation and synthetic credentials. No publishing or deployment.

Acceptance requires matching documented behavior, negative cases, state transitions, persistence and cross-engine tests for each method. Explicitly record unsupported capabilities and unresolved discrepancies. Run language suites, shared contracts, framework integration and independent review. Rollback scoped changes if necessary.
