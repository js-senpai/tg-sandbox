# Native Node.js and Python engines

## Goal and decisions

Replace the Go runtime for new packages with independent Node.js and Python engines. Both must cover the current Go feature set before the first release. Keep one repository and separate package versions and release jobs. Use a new persistence format. Reading or migrating Go databases is outside the first release.

Baseline: main at ba5be67. Go remains the behavioral reference during development. No publication, deployment, credential changes or protected merges are authorized by this plan.

## Ownership

- Node developer owns `sdk/node/**`.
- Python developer owns `sdk/python/**`.
- Infrastructure developer owns `.github/workflows/**` and `site/**`.
- Team lead owns shared contracts, repository documentation, integration and acceptance.

## Ordered work

1. Inventory the existing methods, control endpoints and tests. Define shared HTTP fixtures and startup contract. Capture the Go baseline where executable verification is available.
2. Implement local HTTP servers and SDK lifecycle in both languages. Preserve loopback binding, authenticated control, synthetic credentials, strict parsing and bounded requests.
3. Port features in groups: messages and polling, users and bots, groups and channels, media and keyboards, Business, Mini Apps, Stars, webhooks, scenarios, snapshots, faults and persistence. Port Studio and MCP against the same contract.
4. Verify shared scenarios and language tests, including error responses, isolation, concurrency, restart and storage failures. Record any missing behavior before removing Go from active builds.
5. Build and install npm and Python packages in clean environments. Use separate manual release workflows and immutable version tags. Preserve historical release verification.
6. Update English project documentation, site content and compatibility tables from verified behavior. Check static output, links, metadata and responsive pages.
7. Review the full diff and run independent acceptance checks. Retire active Go workflows and code only after the full parity gate passes. Keep historical releases and tags intact.

## Acceptance

- Each installed package starts without a binary path or a Go installation.
- Both engines pass shared contract scenarios and the feature inventory. Studio and MCP work against each engine.
- No external traffic by default. Control endpoints require authentication. Invalid requests do not mutate state.
- Both packages persist and restore their own new format. Go database compatibility is excluded.
- CI builds and checks both packages and the site. Publishing requires explicit manual authorization.

## Risks and rollback

The Go implementation contains extensive state and transaction behavior. Matching endpoint names alone does not establish parity. Retain Go and existing release artifacts until acceptance. Revert the new package changes if parity or installation checks fail. Do not modify existing published versions.

## Progress

Scope approved by the owner. The two native implementations, package workflows, shared contracts, Studio and MCP adapters are present in the working tree. Go remains available as a reference. No package has been published.

## Decision log

- Keep one integration branch and use independent package versions and release tags. Avoid permanent language branches that can diverge.
- Use each language's standard HTTP and SQLite facilities. No Go executable is distributed or launched by the new SDKs.
- Keep new engine database formats independent. A Go database or a database from the other engine is outside the supported import path.
- Keep historical Go workflows available for manual verification. The new release workflow builds one selected package and requires a protected main commit and matching version tag.

## Verification and remaining gates

- Shared HTTP, security, automation and MCP contracts run against each engine in CI.
- The Go comparison covers 49 normalized scenario responses and 47 method validation responses per engine. It ignores timestamps and implementation-specific snapshot byte counts.
- Real pinned framework fixtures and Chromium Studio and Mini App checks have been exercised locally. See [status](../STATUS.md) for the recorded results.
- The OS and runtime version matrix requires hosted CI. Publication, deployment and protected merges require separate owner approval.
- Review the final diff and record final test results before declaring the release ready.
