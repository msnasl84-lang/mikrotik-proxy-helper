# RND local metadata preview — stage 1.34

Status: source baseline validated in CI; no new release archive or hardware acceptance.

## Validated baseline

- Branch: rnd/universal-proxy-v2
- Source baseline: da01b7bd9faa43a3b92cc22c6ccae7294b67f444
- Existing application version string: 0.3.0-dev.11 (unchanged)
- ARMv7 build and emulated package tests: [PASS](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48168758999)
- Isolated validation: [PASS](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48168759027)
- Resource benchmark: [PASS](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48168759025)

## Preview scope

- Subscription Management: local name and URL record storage, individual add/edit/delete, offline URL syntax validation.
- Offline Validation Report: aggregate parser classifications for synthetic sample text.
- Manual Profile Notes: descriptive names and notes only.
- Authenticated local API and simulated UI test coverage.

## Known limitations

- New local subscription records do not drive the existing operational subscription workflow.
- Manual notes are not executable profiles.
- A basic parser classification does not establish protocol compatibility or connectivity.
- Browser tests use simulated DOM/API; real browser acceptance is outstanding.
- Local subscription URLs are stored in a permission-restricted file, not encrypted at rest. Do not use real secrets in preview testing.
- ARMv7 emulation is not RB4011 runtime validation.
- No new container archive has been generated or verified for this baseline.
- Existing application version does not distinguish this preview from earlier builds. Use exact source commit as the identifier.

## Acceptance criteria for a future local-only preview

- Identify exact source revision and verify provenance of any preview artifact.
- Record its checksum, architecture and actual CI result.
- Verify authenticated page access and all three panels in an isolated environment with synthetic inputs.
- Verify local persistence, rejected mutations and reload behavior.
- Keep production installation and operational network changes outside this preview's scope.

This document does not authorize a deployment or certify a release.

## Stage 1.37 — packaging preflight (review only)

- Validated application revision: 05f4166f156bbe001e4ddf93f532ddac74e5abf7, version 0.3.0-dev.12.
- CI: [ARMv7](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48169446088), [validation](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48169445595), [benchmark](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48169445800) all passed.
- The existing artifact workflow records the source commit, archive checksum and image inspection metadata. This review did not execute it.
- Its image architecture assertion checks linux/arm, not the ARM variant explicitly. Variant evidence remains an acceptance requirement.
- The Dockerfile specifies a non-root runtime user; writable mounted data-directory ownership still requires isolated runtime verification.
- Base images are specified by tags rather than immutable digests; the external dependency is selected by tag. Fully reproducible build provenance is not established.
- The artifact workflow runs Go tests; it does not itself run the simulated JavaScript tests. Their successful CI result is separate evidence for the validated revision.
- No new archive, archive checksum, image inspection result or real browser acceptance evidence exists for this revision yet.

Preflight conclusion: source-level checks passed; archive and runtime acceptance remain open. No deployment or build is authorized by this review.


## Stage 1.38 — local-only preview acceptance matrix

All checks require recorded evidence. Pending is not a pass.

| ID | Acceptance criterion | Required evidence | Status |
| --- | --- | --- | --- |
| A01 | Application source version 0.3.0-dev.12 | Exact application revision and successful CI | PASS for application revision 05f4166f156bbe001e4ddf93f532ddac74e5abf7 |
| A02 | Archive provenance | Artifact source revision matches reviewed source | Pending |
| A03 | Archive integrity | Independently verified SHA-256 | Pending |
| A04 | Target architecture | Explicit ARMv7 evidence, not only linux/arm | Pending |
| A05 | Runtime permissions | Non-root identity and writable isolated test data directory | Pending |
| A06 | Local page authentication | Authorized and unauthorized browser checks | Pending |
| A07 | Local subscription metadata | Synthetic add/edit/delete and reload checks | Pending |
| A08 | Offline report | Synthetic content and expected aggregate counts | Pending |
| A09 | Manual notes | Synthetic name/description save and reload | Pending |
| A10 | Persistence and rejection | Prior data preserved on invalid local input | Pending |
| A11 | Isolation | Evidence that the test environment has no external network access | Pending |
| A12 | Reproducibility | Recorded immutable dependency identities | Pending |

Acceptance is limited to descriptive metadata and offline reporting. Do not use production credentials, provider links, operational configurations or live router changes. A failed or missing mandatory check leaves the preview unaccepted. This matrix is a documentation-only review and does not create, run or deploy an archive.
