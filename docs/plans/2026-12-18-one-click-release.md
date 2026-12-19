# Workflow-driven SDK releases

## Goal and baseline

Baseline `e9ba708afc7890949b50199a9e37d25ec06902cd`. Allow a maintainer to start both SDK releases from one GitHub Actions dispatch on protected main. Create immutable matching tags in the workflow, verify the packages, and publish using trusted publishing.

## Scope

Keep the existing single-engine modes. Use npm trusted publishing with explicit direct-publish permission and PyPI OIDC. No long-lived tokens or automatic release on push. Registry account configuration remains an owner action when required.

## Ownership

The workflow specialist owns `.github/workflows/publish-engines.yml`, release preparation scripts and their tests. The team lead owns this plan, publishing documentation, status and changelog.

## Tasks and acceptance

1. Validate protected main, exact SHA, matching stable package versions and existing tags before creating tags. Never move an existing tag.
2. Run the existing contract and installed-package checks for both engines, with separate artifacts and minimal permissions.
3. Publish npm and PyPI from the same dispatch using their trusted environments. Preserve single-engine and build-only modes.
4. Test release preparation with Python unittest and validate the workflow in the existing CI. Document setup and recovery after a partial release.

## Verification

Use `python -m unittest discover -s tests -p 'test_release*.py' -v` and existing hosted checks. Inspect the complete PR and workflow permissions. Publication requires an explicit dispatch and registry-side OIDC configuration.

## Risks and rollback

Tag rulesets may deny the workflow token. Registry permissions may allow staging only. Stop on conflicts and use existing single-engine recovery modes for a partially published release. Revert the workflow change to restore the prior process. Published versions and tags must not be overwritten.

## Progress

- Baseline and existing release workflow inspected.
- Implemented the release-all matrix, immutable tag creation, trusted publishing and registry verification.
- Added helper and workflow policy tests to the existing foundation checks.
- Independent review identified and resolved the Python artifact name and direct npm recovery gaps.
- Hosted CI and final review are pending on the pull request.
