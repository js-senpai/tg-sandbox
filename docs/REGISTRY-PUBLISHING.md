# Registry publishing through GitHub Actions

**Current status (2026-12-17):** source RC1 and both source-wrapper SDKs are public. [First submission](https://github.com/js-senpai/tg-sandbox/actions/runs/50045462654); [public downloads and clean Linux runtime tests](https://github.com/js-senpai/tg-sandbox/actions/runs/50051336121). [npm 0.1.0-rc.1](https://www.npmjs.com/package/tg-sandbox/v/0.1.0-rc.1) · [PyPI 0.1.0rc1](https://pypi.org/project/tg-sandbox/0.1.0rc1/). Native redistribution remains blocked. Never repeat the first upload. PR #10 is merged at 4aa3d2e; all 12 PR checks and 10 post-merge workflows passed. Build-only CI does not establish npm-side OIDC authentication.

## Trusted publisher setup for future releases

Preserve the existing protected main branch and environment restrictions; require suitable environment reviewers when supported. The future workflow retains its filename and environments, uses short-lived OIDC only, and does not read the bootstrap npm secret. Actual npm-side connection creation requires the authenticated package owner. Configure it immediately before the next approved release: npm expires a newly configured connection if no successful publish validates it within two days. Do not publish a dummy release to test authentication.

| Field | npm | PyPI | optional TestPyPI |
| --- | --- | --- | --- |
| Package/project | tg-sandbox | tg-sandbox | tg-sandbox |
| Provider | GitHub Actions | GitHub Actions | GitHub Actions |
| GitHub owner | js-senpai | js-senpai | js-senpai |
| Repository | tg-sandbox | tg-sandbox | tg-sandbox |
| Workflow filename | publish.yml | publish.yml | publish.yml |
| Environment | npm-publish | pypi | testpypi |

In npm package Settings → Trusted Publisher add the GitHub Actions connection with stage-only rights. Leave direct npm publish and dist-tag management disabled. After the first successful future OIDC stage/approval, restrict traditional token access and revoke the bootstrap granular token and remove its GitHub secret. No code should use the old token. The previous PyPI upload already proved its Trusted Publisher works; retain that configuration. TestPyPI is optional and separate.

## Future release procedure (merged and CI-verified; actual future OIDC submission pending)

1. Review the exact source-wrapper-only release scope, source and third-party obligations; no native binaries. Prepare and review the intended version in protected main; create a matching release tag on the approved main commit. Keep tags immutable. Do not create a tag merely to test the pipeline.
2. Open [Publish source SDK packages (OIDC)](https://github.com/js-senpai/tg-sandbox/actions/workflows/publish.yml), Run workflow from main. Enter the exact approved source_tag and its full lowercase expected_sha. Both must match the workflow's current protected main checkout; inputs never select executable code. Dispatch before advancing main, and do not retarget a release tag. Supported canonical versions: vMAJOR.MINOR.PATCH or vMAJOR.MINOR.PATCH-rc.N. RC1 upload is blocked; older versions are rejected. Historical RC1 evidence remains in the separate public verifier. PR builds use a nonpublishing v0.1.0-rc.2 metadata fixture on the PR checkout; this does not authorize or create that release. For example, v0.1.0-rc.2 maps to npm 0.1.0-rc.2 and PyPI 0.1.0rc2; illustrative only, not an approved release.
3. First choose build-only (default), inspect all three platform results and manifests. The policy verifies tag-to-commit identity, equality to the workflow's protected main SHA, version mapping and source-wrapper artifact boundaries. Stable uploads require the additional confirm_stable input, which deliberately sets npm latest; prereleases use next.
4. After explicit owner release authorization, select stage-npm, testpypi (optional), publish-pypi or publish-both. Build/test jobs have no OIDC publishing rights. Only the exact tested Linux wrappers are retained for explicit upload; isolated registry jobs recheck manifest hashes and reject an existing target version. OIDC grants actual registry authorization. A production project must already exist. No skip-existing, no publication from pull requests, push or tags.
5. Approve the npm stage with MFA. Verify exact new public registry versions, hashes and clean installations before updating docs. If one registry succeeded and the other failed, verify actual availability and retry only the missing registry after diagnosing the failure. A new dispatch requires the approved tag to match current main; if main advanced, use the original reviewed run where a targeted retry is appropriate, or require a separately reviewed recovery procedure. Never blindly rerun a successful upload. If an npm stage already exists, review/approve it instead of staging again.

No new version is authorized by this guide. No native executable is included or downloaded. No permanent PyPI API token is required.

Official documentation: [npm Trusted Publishing](https://docs.npmjs.com/trusted-publishers/), [npm staging](https://docs.npmjs.com/staged-publishing/), [PyPI Trusted Publishing](https://docs.pypi.org/trusted-publishers/using-a-publisher/), [GitHub environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments).

Historical first-release workflow and decisions are preserved in Git at ece9a09ba810c2ae49fb77900736b3954c78f12a and [handoff](HANDOFF.md).

## npm storefront correction — 2026-12-17
Public npm registry read-back confirmed latest=0.0.0-stage (temporary stub), next=0.1.0-rc.1 (real published wrapper). The unversioned package page shows the stub; the exact RC1 page renders its short README with no keywords. Preserve immutable RC1 and use exact install instructions. New registry README template, descriptive package metadata and keywords are staged by the existing source-wrapper preflight, with archive validation and expanded local roundtrip matching the example. Existing Python README, dependencies, native-distribution gates, source code, credentials and tags are unchanged. A new approved package version is necessary to publish the improved README. Owner must separately decide whether to point latest to the clearly marked prerelease (to fix default install) or keep prereleases off latest and publish a genuinely approved stable version later. Never leave users unknowingly installing the temporary stub. npm-side tag write and future OIDC authentication require authenticated owner action; no new release/tag or dist-tag mutation performed by this PR.
