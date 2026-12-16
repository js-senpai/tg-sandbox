# Source release preparation — proposed 0.1.0-rc.1

Status: draft, 2026-12-16. Proposed source-only release, **not published**. Keep the original technical candidate e2744cf immutable; dd57873 is the verified post-license baseline. The documentation update requires its own CI verification.

## Scope and version

- Proposed Git tag: `v0.1.0-rc.1`. This is an initial release candidate, not a stable 1.0 promise. Owner approval and tag availability check required before creation.
- Ship the reviewed project source via GitHub's source archive only. No native executable, wheel, npm tarball, dependency vendor tree, runtime database or build output attached to a release.
- Local build: Go 1.27.5 or a newer supported security-patched toolchain, Node.js 22+ or Python 3.10+; see [local development](LOCAL-DEVELOPMENT.md) and [SDK](SDK.md). Dependency acquisition may need internet, bot testing stays local.
- Registry packages remain unpublished, with provisional names and unchanged alpha metadata. No npm/PyPI name availability or ownership claim; no registry credentials or publishing actions needed for a source-only release.
- Preserve Apache-2.0 project license, independent branding and third-party terms. Source-only scope avoids bundling the identified native dependency code; it is not legal clearance. Existing modernc redistribution blocker stays open for native artifacts.

## Proposed GitHub release notes (draft)

TG Sandbox 0.1.0-rc.1 — Source preview

A local-first Telegram Bot API emulator for testing bots without a real Telegram account or production token. Includes a shared Go runtime, source Node.js and Python SDKs, seven-workspace Relay Studio, supported virtual chats, media, Business, Mini Apps, Stars, snapshots, scenarios and local MCP tools. See the documented compatibility matrix for the tested subset and exact framework versions; no MTProto or full Telegram parity claim.

Build from the checked-out source using the documented Go toolchain and run the source SDK examples. No precompiled binaries or registry packages in this preview. Initial dependency download may require internet access. Use synthetic fixtures and private database paths; do not expose the runtime publicly.

## Release execution gates

1. Check the exact selected source commit's nine existing CI categories and review the source documentation diff. Confirm source tree scope and the existing manifest-only packaging output; no new audit framework.
2. Obtain owner acceptance and approval of source-only scope, proposed version and target commit. Independent QA unavailable so far; record this limitation.
3. After explicit approval, verify tag availability, merge the canonical integration PR #4 into main using the approved method, and verify the resulting source SHA before creating the prerelease/tag. Do not merge stale PRs #1–3 wholesale. No native attachments, registry release or production deploy by implication.
4. Separately approve the canonical site origin and deployment; follow [deployment](DEPLOYMENT.md) and verify actual public responses.
5. Native distribution remains separate until the concrete modernc obligations are resolved and registry names/platforms and package versions are approved.

## Verified baseline

At dd57873 all nine workflow categories passed: Foundation 49151340491, Runtime 49151340468, SDK 49151340493, Frameworks 49151340551, MCP 49151340599, Browser 49151340532, Advisories 49151340464, Packaging 49151340530, Upgrade 49151340533. Packaging run 49151340530 all three jobs succeeded; retained SDK manifest IDs Linux 16692066752, macOS 16691024309, Windows 16692440265, plus existing license-review reports; no native SDK archives. Earlier c96b789 run 49151068183 job logs explicitly confirm the project license in all three archives and offline npm/Python installation on all hosts. All 350 tracked blobs at dd57873 inspected by path; no tracked vendor, dist, node_modules, native archive or executable-extension path found. This is path inspection, not an exhaustive content/legal audit. Source release preparation only: propose 0.1.0-rc.1 (source tag), keep current alpha package metadata and private flags; registry names not reserved/verified. Updated Node and Python documentation installation pages with concrete local build and first-test steps, clarified troubleshooting and manifest-only CI. One static red/green content predicate passed; rendered site and actual new quickstart CI pending. Prior SDK lifecycle evidence covers source use; not a new manual source build. No dependency/runtime/design change, tag, publication, merge or deployment. Independent QA unavailable. Native redistribution gate remains open.

No new tooling or source archive publication in this preparation task. Rollback: revert the scoped documentation change before publication; after release, do not rewrite published tags silently.
