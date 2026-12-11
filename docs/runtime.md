# WireGuard Node runtime statistics

`client.RuntimeStats(ctx, executionID)` reads the WireGuard Node's Go
runtime metrics. The wire methods are **POST /v1/stats/runtime** with a
JSON `execution_id` and **GetRuntimeStats** over gRPC. Both use the same
owned execution check. An administratively down interface remains
readable while it is still owned. Stop or external deletion makes the
sample unavailable, and an earlier execution ID cannot read a newer one.
This check does not imply a functioning user tunnel or internet access.

`goroutines`, `gc_cycles`, `alloc_bytes`, `total_alloc_bytes`, `sys_bytes`,
`mallocs`, `frees`, `live_objects`, and `pause_total_ns` describe the Node
process, not the kernel or the host. `live_objects` equals `mallocs`
minus `frees`. The runtime and GC snapshots are collected during the
same request but are not an atomic system-wide sample. Cumulative Go
counters carry across interface replacement. `uptime_seconds` is the
elapsed whole seconds since the current interface was created, so only
that field starts from zero for a fresh execution. Attaching again to
an existing execution does not change it.
