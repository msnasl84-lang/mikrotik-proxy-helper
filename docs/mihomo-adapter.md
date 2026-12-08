# RND-06.3 — Mihomo offline builder
References:
- https://wiki.metacubex.one/en/config/inbound/port/
- https://wiki.metacubex.one/en/config/general/
- https://wiki.metacubex.one/en/config/rules/
- https://github.com/MetaCubeX/mihomo/releases

Initial scope: plain VLESS TCP, no TLS, no TCP HTTP header; one SOCKS listener
and one explicit catch-all proxy rule. JSON is used as a YAML-compatible subset,
subject to validation with the selected Mihomo binary.
No health-check group, automatic parallel probing or direct fallback rule.
Endpoint DNS bootstrap and DNS leak prevention require separate validation.
UDP configuration is not evidence of successful UDP relay.
No binary installation, live runtime integration or provider connection.
Current HTTP-header provider profiles are rejected, not silently converted.
Exact release, ARMv7 artifact, config test and runtime checks remain required.
