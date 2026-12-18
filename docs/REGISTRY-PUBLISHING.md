# Publish standalone SDK packages

The [engine release workflow](../.github/workflows/publish-engines.yml) runs on protected `main`. Use separate tags `node-vX.Y.Z` and `python-vX.Y.Z`, each matching the corresponding package manifest and the exact release commit. Run the workflow with that tag and the exact commit SHA. Use `build-only` to verify the archive, installed package and checksums before submitting.

Configure npm Trusted Publishing for this repository with workflow filename `publish-engines.yml` and environment `npm-publish`. Configure the PyPI trusted publisher with the same workflow filename and environment `pypi`. Dispatch `stage-npm` for the Node tag and approve the staged package in npm. Dispatch `publish-pypi` for the Python tag. Verify each exact published version by installing it into a clean environment and exercising the local SDK before updating public installation instructions.

The historical wrapper release flow and its evidence are available in [Git history](https://github.com/js-senpai/tg-sandbox/blob/ba5be67/docs/REGISTRY-PUBLISHING.md).
