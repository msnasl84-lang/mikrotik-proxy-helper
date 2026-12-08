# RND-07.5 — DNS path guard
Initially blocked; only a verified target/generation may enable the guard.
Literal private SOCKS5 endpoint, explicit literal resolver allowlist, no
hostname resolution, no direct retry. TCP CONNECT supports DoH, DoT and
opt-in plain TCP. UDP is rejected until SOCKS UDP association is verified.
Block cancels in-flight dials and closes established guarded connections;
old generation dialers cannot reconnect. Call Block before changing WAN,
profile, mode or core; invalidate cache and reject outstanding old-generation
answers at the consumer before enabling a new generation.

The guard only restricts the DNS client socket destination; a trusted SOCKS
server may still route upstream incorrectly. It is not a firewall or proof
of no leak. No-auth SOCKS requires isolated trusted transport. No live
wiring, no actual RouterOS changes. RouterOS must enforce client egress,
including IPv6, external DNS/DoT and application DoH policy, while preserving
explicit direct mode and LAN2 direct routes. LAN1 VPN and LAN2 FO2 scenario
3 use tunneled DNS; blocked mode fails closed; LAN3 unchanged. Bootstrap
has separate authorized scope. No new provider session. Packet capture
and adversarial transition testing required before production.
