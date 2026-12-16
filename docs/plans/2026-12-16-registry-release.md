# Registry release plan — proposed, not authorized

Baseline: public source-only v0.1.0-rc.1 (b24f0e640fd1474901c87eba1a615df4637c7b4e). Instructions requested, not publication. Native distribution remains gated by actual applicable modernc generated-code obligations (see [exact review](2026-12-13-exact-generated-source-review.md)). No repeated audit or automatic publishing.

## Choose distribution scope

- Recommended initial preview: source-wrapper-only SDKs requiring an explicit locally built Go executable. Do not bundle executables; remove npm optional runtime dependencies in this packaging mode, verify Python wheel contains no executable, test explicit runtime path and error handling. Proposed packaging change, not implemented. Review actual artifact contents and applicable licenses before any upload including test registry.
- Native convenience distribution: resolve documented obligations before distributing affected binaries. Reuse platform packaging harness. Confirm architectures and npm scope ownership. Do not publish untested runtime packages or references to nonexistent versions.

## Preflight and release sequence

1. Verify registry name ownership/availability: npm view tg-sandbox name version; npm view @tg-sandbox/runtime-darwin-arm64 name version; https://pypi.org/project/tg-sandbox/. A 404 alone does not guarantee claimability. Enable MFA. Proposed versions npm 0.1.0-rc.1, PyPI 0.1.0rc1. Keep alpha/private metadata until reviewed preparation PR. Add project URLs and package-specific README.
2. Source-wrapper-only mode: build and test exact staged npm tarball and Python wheel with user-built runtime; inspect for binaries, unwanted data, secrets, unresolved dependencies. Native mode: close distribution gate first; build each supported OS/arch with pinned toolchain and python scripts/package-sdk.py, then python scripts/test-installed-sdk.py in clean directories. Existing outputs are private development packages; do not upload as-is. Verify exact hashes, notices and actual install/message roundtrip; rerun cancelled macOS verification. Linux wheel tags do not imply manylinux certification.
3. After separate approval, publish npm with dist-tag next, not latest. Native mode: approved platform runtime tarballs first, shared SDK once. Prefer approved GitHub Actions workflow with trusted publishing and protected environment; no credentials in source.
4. Manual npm example only after approval and preparation: npm login; npm whoami; npm publish <verified-sdk.tgz> --access public --tag next --dry-run; then same without dry-run. Verify npm view tg-sandbox@next version and isolated npm install tg-sandbox@next.
5. Python: install twine; python -m twine check <verified-wheel.whl>; upload reviewed files to TestPyPI with python -m twine upload --repository testpypi <verified-wheel.whl>; test exact version; then python -m twine upload <verified-wheel.whl> for same approved files. Prefer PyPI Trusted Publishing. Verify python -m pip install --pre tg-sandbox==0.1.0rc1 (proposed name/version). No raw development artifacts or unreviewed sdist.

Official docs: https://docs.npmjs.com/cli/publish/ ; https://docs.npmjs.com/getting-started/using-tags/ ; https://packaging.python.org/en/latest/tutorials/packaging-projects/ ; https://docs.pypi.org/trusted-publishers/using-a-publisher/ .

## Acceptance and rollback

Exact package contents, licenses, version, target install and actual local message roundtrip verified. No real credentials. Show registry install commands only after actual package availability. Do not move existing source tag. Revoke mistaken credentials, deprecate npm version or yank PyPI release when appropriate; deletion does not guarantee version reuse. No credentials, publishing workflow or artifacts added by this plan.
