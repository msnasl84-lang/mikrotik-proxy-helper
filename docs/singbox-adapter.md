# RND-06.2 — Sing-box offline builder
Reference: https://sing-box.sagernet.org/configuration/outbound/vless/
Reference: https://sing-box.sagernet.org/configuration/inbound/socks/
ARMv7 release evidence: https://github.com/SagerNet/sing-box/releases/expanded_assets/v1.14.1

The initial builder accepts plain VLESS TCP without TLS or TCP HTTP headers.
Xray raw TCP HTTP camouflage is not silently converted to HTTP transport.
Current provider profiles using HTTP headers remain Xray candidates only
until exact compatibility is independently demonstrated.
No network connection, runtime registration, or production change.
Generated JSON requires exact binary validation, including DNS configuration
for hostname endpoints, and target ARMv7 runtime verification.
ARMv7 artifact existence does not prove RouterOS compatibility.
