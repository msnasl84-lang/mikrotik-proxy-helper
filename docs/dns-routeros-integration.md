# RND-07.7 — RouterOS integration contract
Legacy Helper reads router-status.json with mode, desired_mode, active_profile,
xray, tun2socks, route, message and updated_at. Those fields do not establish
a trusted generation, per-LAN routing or kill-switch evidence. Do not reuse
legacy status as authorization. The new versioned RouterSnapshot is a
separate proposed contract, not a deployed RouterOS file format.
RouterOS owns WAN selection, routing, firewall, DNS interception and kill
switch. Helper owns resolver policy. LAN1 VPN uses tunnel DNS; blocked
denies; explicit direct mode is authorized separately. LAN2 direct scenarios
retain their WAN DNS policy; FO2 VPN fallback uses the same active tunnel.
LAN3 is unmanaged by this engine. Direct is a route classification, NOT
a direct-dial implementation. Transition or stale/invalid status denies
managed traffic. Gate rejects replayed snapshots in process memory.
Before any runtime change: block guard and gate, drain old requests,
invalidate cache, establish routes and core using shared session lease,
verify path and kill switch, publish fresh generation, reset DNS failover,
enable guard, verify resolver then allow requests. On failure stay blocked.
This commit supplies only the status decoder, route authorization gate and
unit tests. Trusted snapshot producer, protected atomic IPC, persistent
generation, real packet-path probes, DNS listener, runtime orchestration
and actual RouterOS firewall rules remain required. No changes to router,
legacy Helper, existing status files or production branch.
