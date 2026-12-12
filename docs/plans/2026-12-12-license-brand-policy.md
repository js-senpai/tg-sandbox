# License and brand policy

Baseline: 8f97985bf7472ea435ad767cf467224c454ac559. Scope: documentation and repository license only; no runtime, visual asset or deployment changes.

Acceptance: full Apache-2.0 license; README and status aligned; mandatory no-third-party-logo rule in AGENTS.md, product/design policy, roadmap and PR checklist; all host adapters already reference AGENTS.md. Release gate requires review of rendered and distributed assets and license obligations.

Tasks: [x] Inspect baseline docs and host entrypoints. [x] Obtain standard Apache-2.0 text from SPDX license-list-data. [x] Update policy and release gates. [ ] Verify CI and obtain owner review before merge. [ ] Conduct actual asset and trademark clearance review before public release.

Decision: retain original TG Sandbox branding and allow blue styling; no official or confusingly similar third-party marks. No trademark clearance claimed. Rollback: revert this documentation commit after owner review; already granted license rights are not necessarily revocable. No independent QA or local build executed in this documentation-only change.
