# RND-07.1 — DNS policy foundation

Observed production history (operator investigation): UDP DNS queries timed
out while TCP DNS succeeded in some tests; cached answers remain a caveat.
A forced SafeSearch address was observed. Neither observation alone proves
the location or mechanism of interference.

Separate endpoint bootstrap from client DNS. Endpoint bootstrap must not
depend on the tunnel it is trying to establish. Plan explicitly authorized
bootstrap endpoints, authenticated resolver identity, bounded cache TTL and
recovery; do not silently route client queries to bootstrap DNS.
For tunneled client DNS prefer authenticated DoH or DoT over the existing
active session. Test TCP independently of UDP. Plain TCP/UDP inside the
tunnel is explicit opt-in only. Never automatically fall back to direct DNS.
Do not create a second provider session for DNS testing.

This increment selects only fresh, target/generation-bound evidence with
reachability, integrity and tunnel-path verification; encrypted transports
also require authentication. These checks are inputs, not yet measurements.
Resolver order is operator policy; no fixed public resolver assumed.
Integrity probes must distinguish controlled known-answer tests, DNSSEC
validation where applicable, normal CDN/geolocation variance and negative
responses. A differing IP alone is not proof of manipulation.
Future implementation: actual DNS transport clients, validated TLS identity,
bootstrap, DNS cache, bounded timeouts, leakage tests and per-LAN routing.
Respect FO2 direct mining routing; no forced LAN2 or LAN3 DNS route changes.
RouterOS kill switches, IPv4/IPv6 policies and client DNS interception must
be validated before deployment. No DNS listener or router changes yet.
