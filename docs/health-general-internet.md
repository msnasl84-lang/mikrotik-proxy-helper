# RND-08.3 — General internet health
Use 2–8 distinct operator-configured HTTPS destinations with literal IPs,
authenticated hostnames, exact expected 2xx status and bounded exact body.
No redirects, system DNS lookup, environment proxy or direct fallback.
Sequential scoped dialing must use the existing active session.
Configurable success quorum; unknown observations do not count as failure.
Overall timeout and parent cancellation yield Unknown. Total elapsed time
is not TTFB. Distinct hosts/IPs do not guarantee independent operators.
Fixed expected responses do not prove freshness against a malicious server.
Local TLS fixtures only; actual runtime wiring, endpoint selection, LAN
path proof and production thresholds remain pending. No router changes.
