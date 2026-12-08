# Universal Proxy v2 — R&D foundation

Production baseline: d4ce1b1. Target: RB4011 ARMv7, RouterOS 7.25.2.
This branch does not replace the existing helper or alter RouterOS.

## Requirements
- Core-neutral management, explicit version-specific capability detection.
- VLESS and V2Ray-family compatibility first; compare Xray, sing-box, Mihomo and Hiddify before selecting runtime adapters.
- Other protocols and emergency transports must be independently validated, not marked supported merely because a parser recognizes them.
- DNS integrity, authenticated encrypted DNS, bootstrap independence, bounded last-known-good endpoint cache, no silent direct fallback.
- Fast manual switching: measure request, activation, fresh TCP/UDP/DNS probes and client recovery separately. Prefer supported runtime APIs; preserve transactional restart fallback.
- One production session by default until provider limits are verified. Existing flows require explicit drain or termination policy.
- Distinguish partial international restrictions from loss of all physical upstream paths.
- Keep automatic WAN/profile switching disabled until FO1 policy and rollback are validated. FO2 remains separate.
- Offline recovery artifacts and exact-version checks; no secrets committed.

## First increment
Core registry and typed capability/health contracts in internal/controlplane.
No real adapters or RouterOS API privileges, no automatic activation.
Health evidence must not treat unknown UDP or DNS integrity as success where required.
Existing UI, file IPC and production behavior remain unchanged.

## Next acceptance gates
1. Complete source audit (parser, config generation, state races, IPC and process lifecycle).
2. Add transaction coordinator with bounded rollback and crash recovery, then mock tests.
3. Verify exact core versions, ARMv7 builds, runtime APIs and storage budget.
4. Implement isolated adapters, DNS and UDP probes, LAN path verification and provider-compatible test plan.
5. Verify tests and isolated lab results before any deployment. No merge or production image publication from this branch without a separate decision.
