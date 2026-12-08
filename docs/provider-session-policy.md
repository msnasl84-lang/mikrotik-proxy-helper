# RND-05 — Subscription inventory and provider constraint

Operator reports one active VLESS profile/user, unlimited volume, one-month
validity. Treat this account as strictly single-active across production,
isolated probes, core changes, WAN changes and rollback. One router can serve
multiple LAN clients through the same active profile; do not infer provider
permission for parallel sessions or a specific cooldown.

Stage and validate configuration offline. Before any live alternative probe
or activation, stop the old session and verify closure; apply measured provider
release delay if necessary. Never use make-before-break for this subscription.
A single shared lease across all runtime processes and RouterOS is required.
Sequential candidate tests alone do not suffice if production is still active.
Background checks through the existing active tunnel are allowed by design,
subject to provider policy. An inactive-profile live test may interrupt users;
schedule or explicitly authorize it. Automatic failover ON permits controlled
replacement only after sustained failure; OFF remains manual.
Keep expiry metadata nullable; use verified provider metadata or operator date,
not an invented expiry. Unlimited volume does not imply unlimited sessions.

The new parser inventories plain and base64 URI lists, extracts basic VLESS
and VMess metadata and recognizes additional URI schemes. Shadowsocks decoding,
structured JSON/YAML, exact protocol validation, encrypted credential storage,
stable semantic identity, subscription headers and UI integration are pending.
Raw links remain in process memory only in this increment and are omitted from
JSON. Never expose provider links or credentials in logs or commits.
No live connection is made by this package. A detected protocol is not a
supported or healthy profile. Errors intentionally omit raw provider input.
The session lease is a deployment prerequisite, not implemented in this commit.
