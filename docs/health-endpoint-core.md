# RND-08.2 — Endpoint and Core probes
Three separate mandatory scoped dialers: underlay endpoint TCP, private local
SOCKS5 greeting, tunneled TCP CONNECT. Literal addresses only. No default
dialer, no new core or provider session, no hostname resolution. Measure
elapsed probe time separately and label observations with target/generation.
Unverified routing returns Unknown via ErrPathUnverified; cancellation is
not a connectivity failure. All dialers must honor context and scope.
TCP reachability is not provider authentication, SOCKS greeting is not
upstream readiness, and tunneled CONNECT is not a semantic internet check.
The direct underlay probe is TCP-only and must not perform a provider
application handshake. UDP-only protocols need separate capability-aware
probes. Actual WAN binding, runtime generation enforcement, guard wiring,
provider authorization and operational measurements remain pending.
Synthetic net.Pipe fixtures exercise independent path selection and outcomes.
No production router changes.
