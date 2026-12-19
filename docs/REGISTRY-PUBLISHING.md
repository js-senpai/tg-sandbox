# Publish standalone SDK packages

## Release both SDKs in GitHub Actions

Open [Publish independent engines](https://github.com/js-senpai/tg-sandbox/actions/workflows/publish-engines.yml), select **Run workflow**, choose **main** and set **mode** to `release-all`. Leave the tag and expected SHA fields empty. The workflow derives the versions from the package manifests, creates matching immutable tags on the protected main commit, runs the package and contract checks, and publishes both packages. No local commands or Mac checks are needed.

The npm release uses direct trusted publishing. In the npm package settings, configure the GitHub Actions trusted publisher for owner `js-senpai`, repository `tg-sandbox`, workflow `publish-engines.yml` and environment `npm-publish`. Enable the `npm publish` action for that publisher. A stage-only publisher cannot perform the direct release. This is a one-time registry configuration. See [npm trusted publishing](https://docs.npmjs.com/trusted-publishers/).

Configure the PyPI trusted publisher for the same repository and workflow with environment `pypi`. See [PyPI trusted publishing](https://docs.pypi.org/trusted-publishers/). GitHub environments may require reviewer approval according to their settings. Tag rules must permit the workflow's `GITHUB_TOKEN` to create the release tags. Do not add long-lived registry tokens.

## Recovery and verification

Inspect the Actions run and the npm and PyPI package pages. The published versions are immutable. If only one registry succeeded, use the existing single-engine mode for the other engine and its matching tag and full main SHA. Check that the tag still points to that commit before dispatching. Never move a published tag. If main has advanced, use a new matching version and commit for a new release.

The existing `build-only`, `stage-npm` and `publish-pypi` modes remain available for targeted work. Use `publish-npm` for direct npm recovery with the matching Node tag and SHA. `stage-npm` requires maintainer approval with 2FA in npm before it becomes public. The release verification job checks the published descriptions and installs and exercises both exact registry versions in clean environments. Inspect its result and the registry pages after publication.

The historical wrapper release flow and its evidence are available in [Git history](https://github.com/js-senpai/tg-sandbox/blob/ba5be67/docs/REGISTRY-PUBLISHING.md).
