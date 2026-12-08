# RND-06.5 — Unified runtime contract
Reference clients: https://github.com/hiddify/hiddify-app and
https://github.com/throneproj/Throne. Throne documents sing-box, Xray and
extra cores; Hiddify uses its sing-box fork and additional protocol features.
Treat upstream coverage as research targets, not implemented support.
Inventory targets include VLESS, VMess, Trojan, Shadowsocks, Hysteria2,
TUIC, WireGuard, AnyTLS, SSH, Mieru, TrustTunnel, ShadowTLS, NaiveProxy,
Juicity and AmneziaWG. Preserve custom configuration and transport semantics.
Extra drivers may be registered only after version/ABI/config validation.
Current builders are not registered drivers.

This increment implements process-local orchestration with mock drivers:
offline preparation, confirmed stop before start, partial-start recovery,
and active-target probe gating. It does not run external processes or modify
RouterOS. Driver contracts require teardown confirmation and no direct fallback.
Initial target must be reconciled externally. Cross-process lease, durable
journal, gateway routing, provider cooldown, real drivers, and resource tests
remain mandatory. Existing legacy helper is unchanged. No new production
support is claimed.
