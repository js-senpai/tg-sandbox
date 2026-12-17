# Registry publishing through GitHub Actions

**Status (2026-12-17):** source RC1 is public. [Manual release run](https://github.com/js-senpai/tg-sandbox/actions/runs/50045462654) on protected main successfully uploaded [PyPI 0.1.0rc1](https://pypi.org/project/tg-sandbox/0.1.0rc1/) and staged npm 0.1.0-rc.1 with tag next, stage ID 8c33ac14-5192-4bbb-aac0-84b50dcfaee4. All three build/test platforms passed. No native runtime is bundled. Both public downloads and clean Linux runtime tests passed. npm Trusted Publishing setup for future releases remains outstanding. Do not run publish-both again. The instructions below are setup/history; the first submission is already complete.

## Maintainer setup (no upload)

In [GitHub Environments](https://github.com/js-senpai/tg-sandbox/settings/environments), create the proposed environments below and restrict each to the protected main branch. Require review when supported and a suitable reviewer is available. Do not bypass branch or environment protection. Do not add credentials until the actual approved publishing jobs are ready.

| Field | npm | TestPyPI | PyPI |
| --- | --- | --- | --- |
| Package/project | tg-sandbox | tg-sandbox | tg-sandbox |
| GitHub owner | js-senpai | js-senpai | js-senpai |
| Repository | tg-sandbox | tg-sandbox | tg-sandbox |
| Workflow filename | publish.yml | publish.yml | publish.yml |
| Environment | npm-publish | testpypi | pypi |
| Proposed RC1 version | 0.1.0-rc.1 | 0.1.0rc1 | 0.1.0rc1 |

### Python

Enable MFA on PyPI. In [account publishing settings](https://pypi.org/manage/account/publishing/), add a GitHub Actions pending Trusted Publisher with the PyPI column above. If using TestPyPI, configure a separate account and pending publisher at https://test.pypi.org/manage/account/publishing/ with the testpypi environment. A pending publisher does not reserve a name or publish anything. It becomes active on the first successful approved upload. No permanent PyPI API token is needed.

### Node.js

Enable MFA on npm. For a new npm package, plan a staged first release via GitHub Actions using an appropriately scoped, short-lived stage-only granular token if needed. Do not create a placeholder, upload a stage or create a token now. When the first upload is separately authorized and the reviewed publisher is ready, store the bootstrap secret only in the npm-publish environment, stage the exact approved artifact with npm stage publish, and approve it on npmjs.com with MFA. Review npm's current requirements for first-package creation; staging can create a public placeholder. Once the package exists, configure its Trusted Publisher using the npm column above, verify OIDC works, and revoke/remove the bootstrap token. Prefer stage-only trust for human approval of public releases; enable direct publishing only by explicit decision. Use the npm CLI version supported by the current official staging/OIDC instructions. Do not set the stable latest tag for an RC.

## Historical build-only workflow (superseded by PR #8)

After PR #7 is merged, open [Actions](https://github.com/js-senpai/tg-sandbox/actions), select **Publish packages (build only)** and Run workflow on main. Use source_tag v0.1.0-rc.1 and expected_sha b24f0e640fd1474901c87eba1a615df4637c7b4e. This checks the immutable source tag, runs registry name observations and builds/test-installs the source wrappers. Review the registry-release-build-only-manifest and registry-name-observations artifacts. Only manifests are retained; no package or executable is uploaded to a registry. This manual run is not yet verified. HTTP 404 is not name ownership or guaranteed availability.

## Historical publishing design (implemented in PR #8; remaining verification below)

Approve exact distribution scope and applicable obligations, package name ownership, release versions and publication. Implement separate protected publishing jobs on main using pinned actions, short-lived OIDC credentials only in the publishing jobs, exact artifact hash verification, and approval before any registry upload. Test the approved Python artifact in TestPyPI first if authorized. Verify registry versions and clean-install roundtrips before changing public installation instructions. Do not auto-publish from pull requests, pushes or release tags. Preserve the source tag. Native binaries remain gated by applicable third-party redistribution obligations; no change to the Apache-2.0 project license.

Official references: [npm Trusted Publishing](https://docs.npmjs.com/trusted-publishers/), [npm staged publishing](https://docs.npmjs.com/staged-publishing/), [npm token permissions](https://docs.npmjs.com/about-access-tokens/), [PyPI pending publishers](https://docs.pypi.org/trusted-publishers/creating-a-project-through-oidc/), [PyPI publishing](https://docs.pypi.org/trusted-publishers/using-a-publisher/), [GitHub environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments).

See [release checklist](RELEASE-CHECKLIST.md), [registry release plan](plans/2026-12-16-registry-release.md) and [handoff](HANDOFF.md).


## First publication implementation (merged; first run succeeded)
Owner requested first publication to both registries. After the new release workflow passes CI and merges, open Actions → **Publish packages (RC1)** → Run workflow on main. Keep the fixed RC1 tag and SHA. Select build-only (default), stage-npm, testpypi, publish-pypi or publish-both. The upload modes require the exact publishable source-wrapper packages to pass all three OS checks; only the Linux artifacts are handed to isolated publishing jobs. npm stages with the npm-publish environment secret NPM_TOKEN and the next dist-tag; approve on npmjs.com using MFA. PyPI uses the pypi environment and pending Trusted Publisher (no API token). The optional TestPyPI mode needs its separate pending publisher. Existing registry projects cause the first-release workflow to stop; verify ownership before adapting it for subsequent releases or retrying a partial success. Do not rerun a successful upload blindly. The earlier setup section describes the historical build-only state. This is not evidence of successful publication.


## Current maintainer actions
The existing npm stage is now publicly available and hash-verified; do not create a second stage. Confirm the exact versions and artifact digests from public registry endpoints using the read-only Verify RC1 registry downloads workflow. The npm stage log recorded SHA-1 4f4000f5ba633254d7d95a9662717dab46708b75; the PyPI publish attestation recorded SHA-256 0ac1891ebc2bd3817666e2f44777633eb9a8e31afa41a70bbd327587cab6fdb0. Configure npm Trusted Publisher after approval, then revoke bootstrap credentials only after a successful OIDC verification. Future publishing requires a reviewed workflow for subsequent versions; first-release name guard intentionally rejects existing packages. TestPyPI was skipped. Both clean Linux install tests passed; document the exact versions.

Public verification checkpoint: [run 50049410422](https://github.com/js-senpai/tg-sandbox/actions/runs/50049410422) downloaded and verified the PyPI wheel SHA-256; npm returned 404 for the exact version. A separate isolated PyPI installation/runtime smoke has been added to the verifier; results are pending. Do not repeat the original upload.

Latest evidence: [run 50050090877](https://github.com/js-senpai/tg-sandbox/actions/runs/50050090877) job 154294009422 verified both public archive hashes and installed the exact PyPI wheel in a clean Linux venv with real local runtime smoke. npm SHA-256 d31321f653712af0ee05c8b965d57721da9bd328cd29054d118eaeac9e0a84a1. Added corresponding hash-pinned npm public install smoke; result pending. Configure npm Trusted Publisher using js-senpai / tg-sandbox / publish.yml / npm-publish (stage-only); do not rerun first submission. The bootstrap token must not be used for future releases once OIDC is verified. Future version publishing needs a reviewed workflow update.

Final RC1 public-install evidence: [run 50051336121](https://github.com/js-senpai/tg-sandbox/actions/runs/50051336121), job 154298270572, verified both public SHA-256 hashes, installed the exact archives into isolated environments, and passed real runtime smoke for both SDKs, including Node CJS/ESM and WebApp/browser exports. Initial release completed; do not rerun the upload. The preceding checkpoints are historical. Future OIDC publishing still needs separate reviewed version-aware workflow and owner configuration.
