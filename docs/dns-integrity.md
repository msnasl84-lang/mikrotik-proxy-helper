# RND-07.3 — DNS integrity foundation
Require one standard question and correlate transaction ID, opcode, QR,
canonical QNAME, QTYPE and QCLASS. Reject truncation, malformed compression,
invalid record boundaries and selected common record length errors. Accept
structurally valid negative responses and case differences. This is a
conservative structural gate, not a complete semantic DNS parser. Unknown
RDATA remains opaque. No cryptographic DNSSEC validation or proof of
resolver honesty. TLS validates resolver identity, not truth of its answers.
Controlled known-answer probes and DNSSEC validation remain necessary before
claiming anti-hijacking effectiveness. Do not treat different CDN IPs or
SafeSearch alone as proof of an attack. No live traffic or router changes.
