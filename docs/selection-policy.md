# Subscription detection and recommendation
RND-02. No changes to current parser or live traffic in this increment.

Import pipeline: bounded subscription retrieval -> format detection (URI list,
base64, structured JSON/YAML in future) -> normalized inventory with original
provider parameters preserved in secret storage -> exact adapter compatibility
validation -> isolated measurements -> recommendation -> explicit activation.

Never rewrite server-defined protocol, encryption, TLS/REALITY, transport or
credentials to make an incompatible profile appear supported. Unknown fields
must be preserved or rejected explicitly. No secret URLs or credentials in logs.

Selection is per profile/core/WAN, not a global protocol ranking. Prefer measured
reliability over median latency, enforce fresh endpoint/TCP evidence and required
UDP, DNS integrity and LAN path evidence. Insufficient evidence means no
recommendation. A failed or unmeasured candidate must not replace a healthy one
automatically. In crisis scenarios prioritize reachability, not nominal speed.
Use sequential probes until provider concurrent-session limits are established.
Isolated probes cannot claim LAN-path verification; a lab or controlled client
probe is required before strict production acceptance.

Automatic recommendation and automatic activation are different permissions.
Activation remains manual until transaction recovery and FO1 policy are tested.

This commit implements the registry compatibility filter and pure recommendation
function, with mock tests. Actual subscription import, credential store,
measurements, adapter implementations and UI wiring remain future work.
