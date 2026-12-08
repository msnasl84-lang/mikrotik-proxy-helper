# RND-06 — offline adapter foundation

First increment: Xray raw/TCP VLESS configuration builder, loopback-only SOCKS
with UDP enabled, strict rejection of unsupported or ambiguous URI parameters.
The generated JSON includes credentials and must be treated as secret.
No live adapter registration, process startup, RouterOS mutation or network
probe is performed. UDP enabled is not evidence of functioning UDP.
Validate generated config against exact installed Xray binary before use.
Current main and embedded probe Xray versions differ; align or explicitly
record tested versions before comparing results.

A process-local SessionGate reserves one provider session and rejects release
without caller confirmation. It does not prove remote closure or enforce
exclusion across containers, reboots, WAN transitions or RouterOS. A persistent
shared lease, startup reconciliation, teardown evidence and measured cooldown
remain deployment blockers. Do not wire this gate to live traffic alone.

Future adapter work: verify Xray, sing-box, Mihomo and Hiddify upstream schemas,
versions, ARMv7 build artifacts, dependencies, runtime API and resource cost.
No support is claimed for unimplemented adapters, VMess or non-raw VLESS.
Prefer exact compatibility over guessing missing provider parameters.
Keep one active session; offline staging may precede teardown, live testing may
not. Existing legacy probe path remains untouched on this branch.
