# RND-07.6 — Intelligent resolver failover
Core/profile/WAN generation scoped state machine. Retain healthy current
resolver regardless of preference changes (sticky, no automatic failback).
Count distinct reachability failure probes separated by a configurable
interval. During debounce do not authorize DNS serving. Security failure,
missing/stale evidence or invalid route bypasses debounce; select only an
independently verified eligible alternative or block. UDP is excluded
because the current SOCKS guard does not implement UDP association.
Plain TCP only by explicit policy. No direct fallback. Resolver switching
does not restart Core or change Provider profile or WAN.
Initial test parameters: two failures and one-second minimum spacing are
synthetic examples, not production thresholds. Actual probe scheduling,
per-query orchestration, resolver identity/configuration binding, cache
invalidation and RouterOS integration remain required. No live traffic.
