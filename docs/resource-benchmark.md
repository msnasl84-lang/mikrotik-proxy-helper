# RND-06.9 — Resource baseline
Offline synthetic benchmarks: 10/100/1000/4096 inventory and recommendation
candidates, four configuration builders, native CI and ARMv7 QEMU.
Measure ns/op, B/op, allocs/op, parser throughput, executable bytes and
emulator process peak RSS/CPU time. QEMU RSS includes emulator overhead;
neither native nor emulated results establish RB4011 CPU or RAM utilization.
Builder timings do not compare actual core forwarding performance. Current
helper executable may omit unwired packages via linker dead-code elimination.
No live provider traffic or production router changes.
Next physical benchmark requires pinned verified core binaries, storage
inventory, idle/load/peak RSS, CPU, throughput, startup and recovery latency,
one core at a time with synthetic local traffic or explicitly authorized
provider session transition. Avoid parallel provider tests. Budget based on
fresh router measurements; no performance thresholds inferred from CI.
