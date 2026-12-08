# RND-07.2 — DNS transport client
DoH POST with DNS wire messages, DoT and TCP length framing, connected UDP
datagrams. Explicit literal resolver IP plus TLS hostname for encrypted
transports; no system resolver or HTTP proxy environment fallback in this
client. Redirects disabled, bounded deadlines and response sizes, basic
transaction ID/opcode/QR/truncation checks. Plain DNS requires opt-in.
Injected dialer is a mandatory contract, not evidence of tunnel confinement.
No production dialer, SOCKS UDP association, LAN listener, DNSSEC or full
question/answer validation implemented. DoH/DoT and UDP integration tests
remain required; initial tests exercise TCP and fail-closed configuration.
Do not deploy until the dialer and RouterOS path are verified.
