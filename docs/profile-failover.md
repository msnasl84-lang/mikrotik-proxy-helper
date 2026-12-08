# RND-03 — Approved profile failover requirements

## Operator settings
- Persistent Profile Failover ON/OFF; OFF is the safe initial default until explicitly enabled.
- OFF: monitor and report both health checks; never automatically select or activate a replacement. Manual selection remains available.
- ON: Helper may select and activate a verified replacement after sustained failure, subject to transaction and routing coordination.
- Persist an operator-selected default profile for VPN fallback; entering LAN2 FO2 scenario 3 does not change ON/OFF. Use the current verified healthy profile if already running; otherwise prepare the configured default. OFF must not silently substitute a different profile. If the default is unavailable, report that condition.
- Sticky recovery: no automatic failback to a previously preferred profile while current service is healthy.
- Manual requests take precedence and must serialize with automatic transactions. Switching OFF cancels queued automatic requests; an in-flight transaction must finish safely or roll back before reporting manual mode effective.

## Responsibilities
RouterOS owns FO1 WAN decisions, FO2 LAN2 routing and kill switches. Helper owns profile/core selection and health evidence. Runtime adapters execute the selected transport. FO2 scenario 3 uses a stable proxy gateway; Helper handles profile failover without rewriting FO2 routes. No implicit direct fallback.
General and Mining health are independent. Mining checks use the actual configured pool target (currently stratum.braiins.com:3333) through the selected proxy and verify the LAN2 path separately. TCP reachability is a minimum check, not proof of a successful mining session. General web success is insufficient for Mining health.
A shared active tunnel must meet all required active consumers' policies. Separate runtime contexts may be evaluated if no common profile meets both, subject to provider session limits, memory, storage and routing isolation. Do not assume simultaneous sessions are allowed.

## Coordination and safety
Bind fresh evidence to profile, core, WAN and runtime generation. Invalidate after WAN changes. Single transaction owner with bounded recovery and explicit acknowledgment. FO2 never changes main WAN itself. No concurrent WAN/profile mutations. No repeated switching when all candidates fail; bounded backoff, explicit unavailable status. Default profile existence and compatibility checked on configuration changes; cached inventory usable when subscription refresh fails.
Thresholds, cooldown and probe intervals remain configurable and require experiments. Do not deploy until transaction rollback, persistence, adapter compatibility, and client-path tests pass.
