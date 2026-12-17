# Registry preflight — build-only preparation

Baseline: public source RC1 b24f0e640fd1474901c87eba1a615df4637c7b4e. Owner wants publication through GitHub Actions rather than local commands. Registry upload and native redistribution are not approved by this work. Existing native packaging workflow, private SDK metadata, released tag, production website and protection rules are unchanged.

## Scope

- Build and inspect an npm source SDK tarball and a pure Python wheel on Linux, macOS and Windows, using proposed prerelease versions and explicitly private npm staging metadata. Preserve the optional aiogram extra (not installed by the offline base smoke); fail closed if the source dependency declaration changes. Final metadata still needs release review.
- Stage only enumerated wrapper source files, project license and candidate README; no Go executable, bundled platform dependency, installation script or native notices are distributed. The same Go runtime is built locally on the runner solely to test the isolated installed wrappers.
- Validate exact archive entries, identity, license and pure wheel tag, offline install, missing-runtime error and real explicit-runtime message roundtrip. Retain only manifest hashes in public Actions artifacts. No registry upload or secrets, no id-token permission, no publication trigger.
- Existing cross-platform native packaging remains gated by actual applicable third-party obligations and exact CI. Source-wrapper-only preflight is a preparatory option, not a decision to replace the native convenience distribution.

## Execution and acceptance

1. Create a separate branch from merged main; do not merge the pre-squash integration branch. PR #5 handles public copy independently.
2. Add scripts/registry-preflight.py and .github/workflows/registry-preflight.yml. Run PR-triggered build and inspect job log and manifest. No claims of success before observed CI.
3. Verify current registry names/ownership with the owner before creating any package. Registry endpoints could not be verified in this session. A missing name is not a reservation.
4. After scope and applicable license gates are resolved, prepare a reviewed, versioned publish.yml: manual dispatch from protected main, explicit version and approved immutable source SHA, build-only default, protected publishing environments, minimal OIDC permission in publishing jobs only, exact artifact verification, no release/push auto-publication. Configure npm bootstrap/Trusted Publishing and PyPI pending Trusted Publisher only when the publishing workflow is ready. No local publishing.
5. Retain native development package tests and rerun incomplete platform CI. No independent QA available; actual release requires explicit approval and checks. Official references: https://docs.npmjs.com/trusted-publishers/ and https://docs.pypi.org/trusted-publishers/creating-a-project-through-oidc/ .

Rollback: revert only the preflight PR; no registry state is changed. The build-only workflow cannot publish packages. No paid service or deployment introduced.

## First CI result and matrix follow-up — 2026-12-16

PR #6, bffba5d604126d0b44257470a3a5f8afbcb6d0c6, registry preflight run 49867970459, job 153670207266: Linux passed. Actual logs show npm tg-sandbox-0.1.0-rc.1.tgz, pure tg_sandbox-0.1.0rc1-py3-none-any.whl, offline installation and explicit-runtime getMe and /start smoke passed. Manifest-only artifact 17033665446 (575 bytes); no native or SDK package archives uploaded. This is evidence for the preceding commit only. Expand the preflight to the three existing OS runner labels, retain the aiogram extra and record host/toolchain identity per manifest. New checks pending. No independent QA, registry name ownership, native redistribution decision, merge or publication. Registry endpoints were inaccessible through web verification. Existing native packaging and public release remain unchanged.
