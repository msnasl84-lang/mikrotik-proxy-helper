# RND-04 Transaction Manager
This increment is an in-memory coordinator with mock runtime only.
Stage without changing traffic; activate under a single lock; verify fresh
health and required General/Mining service checks; commit or restore and
verify the prior target under an independent recovery deadline.
Unknown recovery state blocks subsequent switching. Automatic requests are
rechecked against ON/OFF and generation. OFF acknowledgment waits for the
current transaction by retrying busy; it does not interrupt rollback.
WAN changes are rejected here; RouterOS FO1 must share a future interprocess
lease and generation protocol. FO2 routing remains RouterOS-owned.
Runtime implementation must enforce context deadlines, exact compatibility,
candidate cleanup, provider session limits and kill switch protection.
The coordinator does not yet persist a crash journal, validate adapter
compatibility itself, or implement restart recovery, router acknowledgment,
queued request cancellation, manual priority or actual hot switching.
Recovery of a previously unhealthy profile may fail verification; this is
reported as recovery-required, not silently declared healthy.
No production wiring or deployment. Tests use synthetic evidence.
