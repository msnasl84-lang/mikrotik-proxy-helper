# RND-06.4 — Hiddify feasibility and experimental builder

Upstream sources inspected:
- https://github.com/hiddify/hiddify-core
- https://github.com/hiddify/hiddify-core/releases/expanded_assets/v5.9.15
- https://github.com/hiddify/hiddify-core/blob/main/docs/router-mode.md
- https://github.com/hiddify/hiddify-core/blob/main/installer.sh
- https://github.com/hiddify/hiddify_config_health/blob/main/docs/cores.md

Release v5.9.15 lists a Linux ARMv7 glibc archive. Upstream describes a
sing-box-derived core and a RouterOS container/gateway deployment option.
This is feasibility evidence, not proof of RB4011 runtime compatibility.

The experimental builder delegates to the existing restricted sing-box
configuration generator. It does not claim native Hiddify extensions,
full subscription conversion, HTTP-header camouflage or new protocols.
No automatic registration, process startup, provider session or routing change.
No invocation of the upstream router installer or scripts.

Before runtime integration: pin artifact and digest, check libc/ABI and
extracted size, verify CLI syntax with exact binary, test offline configuration
acceptance and SOCKS behavior in an isolated environment without production
credentials. Do not assume the sing-box check command is implemented.
Do not enable router mode or run a parallel provider session.
The current tests only verify the wrapper contract; they cannot establish
actual Hiddify binary compatibility. Keep Hiddify unavailable to automatic
selection until those gates pass.
