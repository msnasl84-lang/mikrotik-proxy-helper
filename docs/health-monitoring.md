# RND-08.1 — Health monitoring foundation
Separate underlay endpoint, core readiness, tunneled TCP, tunneled UDP,
DNS integrity, LAN path, general service and mining service. All evidence
is scoped to active target and generation, expires per dimension, and
rejects duplicate/out-of-order observations. Unknown is not failure.
Sustained failure requires distinct observations, threshold and measured
duration; stale gaps reset the failure sequence. Health monitoring remains
active in manual mode; ON/OFF affects only automatic profile replacement.
No automatic failback. General and mining requirements are independent.
The monitor emits recommendations, not activation or RouterOS commands.
Thresholds in unit tests are synthetic, not production settings.
Next increments: real generation-bound probes over existing active session,
HTTPS semantic checks, Stratum protocol checks (not merely TCP port),
DNS and LAN evidence, scheduling, coordination and integration.
No extra provider session, no live probes or production modifications.
