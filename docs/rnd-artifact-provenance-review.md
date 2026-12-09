# Artifact provenance and dependency review — stage 1.87

Reviewed revision: 881bd1ca4ea1680f29354000e63e0a2c461901a7. Sources: Dockerfile, go.mod, .github/workflows/rnd-container-artifact.yml.

## Dependency inventory

| Input | Declared identity | Evidence gap |
| --- | --- | --- |
| Dockerfile frontend | docker/dockerfile:1.7 | Mutable tag |
| Helper builder | golang:1.23-alpine | Mutable tag, no exact image digest |
| Xray builder | golang:1.26-alpine | Mutable tag, no exact image digest |
| Xray source | v26.7.11 (overridable XRAY_VERSION argument) | Tag rather than immutable commit |
| Runtime | alpine:3.22 | Mutable tag |
| Alpine packages | git, ca-certificates, tzdata | No exact package version or repository snapshot |
| GitHub Actions | checkout v4, setup-go v5, setup-qemu v3, setup-buildx v3, upload-artifact v4 | Major-version tags, not commit identities |
| Runner | ubuntu-latest | Moving runner environment |
| Helper go.mod | go 1.23; no declared external module requirements | No exact Go patch release established |

No external registry or dependency resolution was performed; declared identities are not independently verified resolved identities.

## Existing artifact evidence mechanism

The workflow builds for linux/arm/v7, loads the archive, checks linux/arm, stores image-inspect.json and source-commit.txt and generates SHA256SUMS for the TAR. Upload retention is 14 days. The architecture assertion does not explicitly verify variant. Generating a checksum is not independent verification; a source commit text file is not a signed provenance attestation. No new archive was built or inspected during this review.

## Acceptance decision

A02, A03 and A12 remain pending; A04 remains partial. Overall matrix remains 1 pass, 8 partial, 3 pending. A dependency inventory is not a lockfile, reproducibility proof, or supply-chain attestation. The reviewed source does not establish bit-for-bit reproducibility.

Next: define and test a non-operational provenance evidence schema using synthetic fixtures, with explicit missing-evidence handling. No production artifact build, operational integration, deployment, main branch change or router modification.

## Stage 1.94 — structural validation closure

Reviewed revision: b7dea50a3fff6a0a43121f488ec53123325bb53a.

The independent internal/provenance package now checks source commit and digest consistency, platform string, required dependency names, identity syntax and combined report completeness. Native CI run 48276533473 succeeded: 12 artifact evidence scenarios, 15 dependency scenarios and 11 combined report scenarios (including three assertions in TestUnevaluatedReport), 38 total. ARMv7 workflow 48276533278 and benchmark workflow 48276533392 also succeeded. These workflow results do not imply that the new package was separately executed under ARM emulation.

Structural consistency is not authentication: the caller supplies expected commit, measured digest, platform and inventory; the validator does not independently establish them. Dependency kind is record-supplied, not independently bound to a trusted inventory. The report is descriptive and is not an authorization gate. No actual archive inspection, trusted dependency resolution, signed provenance or reproducible build has been demonstrated.

A02/A03/A12 remain pending; A04 remains partial. Close structural validation work within its tested scope. Further synthetic tests without a new defect do not advance release acceptance. Record the outstanding evidence requirements for any future independently authorized release review; no build or deployment is performed.
