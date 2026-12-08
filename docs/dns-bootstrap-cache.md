# RND-07.4 — Bootstrap and bounded cache
Bootstrap is scoped to explicitly allowed provider hostname/profile/WAN.
Lookup is injected and must independently authenticate the resolver and
honor context; no default system resolver is used. Cache only verified
unexpired endpoint addresses, cap TTL, reject private/non-unicast addresses,
invalidate on WAN or policy change. This does not implement a direct
bootstrap network path, TLS endpoint verification or provider reconciliation.
Private provider endpoints are excluded in this conservative initial policy.

Client cache is separate and in-memory, scoped by target, generation,
resolver identity and exact query (excluding transaction ID). Only simple
positive IN A/AAAA answers with exact owner and no EDNS/additional/authority
records are cached. Cap TTL, age served TTLs, rewrite request ID, bound
entry count and copy buffers. No stale serving or negative/CNAME caching.
Caller-supplied verified flag is a contract, not a proof of DNSSEC or
tunnel health. No persistent DNS cache; offline recovery cannot use expired
answers. Actual tunnel dialer, bootstrap transport, generation invalidation
wiring, memory stress tests and router policy remain deployment blockers.
