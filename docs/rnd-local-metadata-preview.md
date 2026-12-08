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
