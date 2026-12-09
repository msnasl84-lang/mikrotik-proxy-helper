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


## Stage 1.78 — consolidated local preview acceptance

Reviewed application source: 6fbbaad670940a19cddef3e90013f9ae98d86472, version 0.3.0-dev.12.
The following status supersedes earlier source-level findings; historical matrices above remain unchanged.

### Verified evidence

- [Native validation and race detection](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48268097248): success, including storage integrity, bounded reads, local HTTP contracts and race checks.
- [ARMv7 build and QEMU tests](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48268097184): success, including explicit GOARM=7 checks and local backend tests.
- [Chromium local browser tests](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48268097147): success, 1.24 seconds for TestLocalMetadataBrowser; authentication, scope labels, local CRUD, rejection and persistence verified.
- [Resource benchmark](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48268097187): success; this does not establish a hardware resource budget.

| ID | Current acceptance status | Evidence or remaining gap |
| --- | --- | --- |
| A01 | PASS (source) | Exact reviewed revision, four successful workflows |
| A02 | Pending | No new reviewed archive provenance |
| A03 | Pending | No independently verified checksum for a new archive |
| A04 | Partial | ELF32 ARM and GOARM=7 source build and QEMU tests; archive architecture not verified |
| A05 | Pending | 0600 file permission tests pass; non-root container data-directory access unverified |
| A06 | Partial | HTTP fail-closed and Chromium authorization checks; packaged runtime not tested |
| A07 | Partial | Local synthetic subscription CRUD and reload pass; packaged runtime not tested |
| A08 | Partial | Offline parser report tests pass; packaged runtime not tested |
| A09 | Partial | Descriptive notes lifecycle passes; packaged runtime not tested |
| A10 | Partial | Rejection, atomic persistence, encoding, size limits and concurrent storage tests pass; packaged runtime not tested |
| A11 | Pending | Browser request interception is not OS network isolation evidence |
| A12 | Pending | Immutable build dependency identities and reproducibility not established |

### Decision

Source-level local preview validation is accepted within the tested scope. Release acceptance is not granted: 1 criterion passes, 6 are partial, and 5 are pending. Local subscription records are not operational subscription inputs; manual notes are not executable profiles. No claim of operational integration, complete network isolation, crash durability, hardware performance or production readiness is made.

Close the source-level local validation work package. Remaining archive and runtime acceptance gates stay open. Proceed to non-operational module contract review with synthetic evidence, rather than repeating local storage validation without a new finding. This documentation change does not build an archive, deploy software, or alter the main branch or router.

## Stage 1.86 — acceptance evidence consolidation

Reviewed revision: 75636f1c014f4f9c98e1e4c8abde5b456c9d49bb (0.3.0-dev.12).

- [Isolated validation](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48272390088), job 148193293676: success. Mandatory non-root test and separate Linux network namespace test passed. Effective UID 1001, only loopback interface (DOWN), empty IPv4 and IPv6 main route tables. In-memory HTTP and private temporary storage checks passed. Race checks and go vet also passed.
- [ARMv7](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48272389975) and [benchmark](https://github.com/msnasl84-lang/mikrotik-proxy-helper/actions/runs/48272389952): success.
- Prior Chromium evidence remains tied to the application baseline in stage 1.78; no new browser run is claimed for this workflow-only change.

| ID | Status | Evidence boundary |
| --- | --- | --- |
| A01 | PASS (source) | Reviewed source and CI evidence |
| A02 | Pending | New archive provenance |
| A03 | Pending | Independent archive checksum |
| A04 | Partial | ARMv7 binary evidence, not packaged architecture |
| A05 | Partial | Non-root temporary directory access and 0600 files verified; mounted container storage not verified |
| A06 | Partial | Source HTTP and browser tests; packaged behavior unverified |
| A07 | Partial | Source local records tests; packaged behavior unverified |
| A08 | Partial | Source offline parser tests; packaged behavior unverified |
| A09 | Partial | Source descriptive notes tests; packaged behavior unverified |
| A10 | Partial | Source persistence tests; packaged behavior unverified |
| A11 | Partial | Network namespace isolation verified for dedicated in-memory local acceptance test only; full packaged runtime unverified |
| A12 | Pending | Immutable dependency identities and reproducibility |

Release status: 1 pass, 8 partial, 3 pending. A05 and A11 advance from pending to partial; no packaged acceptance is granted. No external network access test of full Helper, container, browser or RB4011 is established by this evidence. Network namespace isolation is not a complete filesystem or process sandbox. Close the local harness evidence work package; remaining release gates stay open.
