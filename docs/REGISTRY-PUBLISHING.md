# Registry publishing through GitHub Actions

**Status (2026-12-17):** the [source-only RC1](https://github.com/js-senpai/tg-sandbox/releases/tag/v0.1.0-rc.1) is public. The proposed npm and PyPI packages are not published. [Source-wrapper preflight](https://github.com/js-senpai/tg-sandbox/actions/runs/50011020707) passed on Linux, macOS and Windows; the candidates require a locally built Go executable and contain no runtime binary. The initial source-wrapper distribution is proposed, not a substitute for approval of native distribution. PR #7 prepares a build-only workflow. It has no registry upload jobs or publishing permissions. No local publishing is required or intended.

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

## Build-only workflow

After PR #7 is merged, open [Actions](https://github.com/js-senpai/tg-sandbox/actions), select **Publish packages (build only)** and Run workflow on main. Use source_tag v0.1.0-rc.1 and expected_sha b24f0e640fd1474901c87eba1a615df4637c7b4e. This checks the immutable source tag, runs registry name observations and builds/test-installs the source wrappers. Review the registry-release-build-only-manifest and registry-name-observations artifacts. Only manifests are retained; no package or executable is uploaded to a registry. This manual run is not yet verified. HTTP 404 is not name ownership or guaranteed availability.

## Future publishing gates (not implemented)

Approve exact distribution scope and applicable obligations, package name ownership, release versions and publication. Implement separate protected publishing jobs on main using pinned actions, short-lived OIDC credentials only in the publishing jobs, exact artifact hash verification, and approval before any registry upload. Test the approved Python artifact in TestPyPI first if authorized. Verify registry versions and clean-install roundtrips before changing public installation instructions. Do not auto-publish from pull requests, pushes or release tags. Preserve the source tag. Native binaries remain gated by applicable third-party redistribution obligations; no change to the Apache-2.0 project license.

Official references: [npm Trusted Publishing](https://docs.npmjs.com/trusted-publishers/), [npm staged publishing](https://docs.npmjs.com/staged-publishing/), [npm token permissions](https://docs.npmjs.com/about-access-tokens/), [PyPI pending publishers](https://docs.pypi.org/trusted-publishers/creating-a-project-through-oidc/), [PyPI publishing](https://docs.pypi.org/trusted-publishers/using-a-publisher/), [GitHub environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments).

See [release checklist](RELEASE-CHECKLIST.md), [registry release plan](plans/2026-12-16-registry-release.md) and [handoff](HANDOFF.md).


## First publication implementation (review pending)
Owner requested first publication to both registries. After the new release workflow passes CI and merges, open Actions → **Publish packages (RC1)** → Run workflow on main. Keep the fixed RC1 tag and SHA. Select build-only (default), stage-npm, testpypi, publish-pypi or publish-both. The upload modes require the exact publishable source-wrapper packages to pass all three OS checks; only the Linux artifacts are handed to isolated publishing jobs. npm stages with the npm-publish environment secret NPM_TOKEN and the next dist-tag; approve on npmjs.com using MFA. PyPI uses the pypi environment and pending Trusted Publisher (no API token). The optional TestPyPI mode needs its separate pending publisher. Existing registry projects cause the first-release workflow to stop; verify ownership before adapting it for subsequent releases or retrying a partial success. Do not rerun a successful upload blindly. The earlier setup section describes the historical build-only state. This is not evidence of successful publication.
