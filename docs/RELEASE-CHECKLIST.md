# Release checklist

Status: pre-alpha, source development; no publication authorized. Checked items describe verified prior baselines, not a certification of the integration branch.

- [x] One Go runtime, native Node/Python SDK lifecycle, framework fixtures, SQLite, Studio, Business, Mini Apps, Stars, MCP, scenarios/snapshots and faults — evidence in STATUS.md.
- [x] Eight workflows green on 5bac909a64f1dc6fa191d9a82cd70c483ac6b11b.
- [x] Audited fixture locks and locked regression passed at ebcc77f; Python Linux 3.12 version pins only, not wheel hashes.
- [x] Owner Relay design and docs portal source identified at 88a1328; isolated design branch evidence in its STATUS history.
- [ ] Native notice bundle e8cf1ee packaging CI failed at wheel notice count on three hosts (49121153526); repair and verify archive/install bytes. Remaining embedded/standard library provenance review.
- [x] Selective integration committed: 710deb0 + 902c323; diff against dev confirms no changes to runtime outside Studio presentation, cmd, SDKs, Go modules or fixture locks. Integrated regression still pending.
- [x] Foundation static tests and preflight passed 49125464709 and 49125571253; final candidate rerun required. Accurate public compatibility and LLM/SEO output retained.
- [ ] Chromium real motion, reduced-motion/no-JS fallback, all docs routes, 320px through desktop, no external requests; inspect screenshots and accessibility.
- [ ] All eight integrated CI workflows green; independent review where available; record exact HEAD and run IDs.
- [ ] Owner review of original mark and name; approve and reconcile license PR #2; review and bundle applicable notices, no trademark clearance claim.
- [ ] RC1 packaging, upgrade/rollback, smoke and security gate; explicit approval for public npm/PyPI, GitHub release, production Cloudflare deployment or main merge.
