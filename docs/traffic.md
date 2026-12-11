# Interface traffic

**POST /v1/stats/interface** and **GetInterfaceTraffic** read byte deltas
for the owned interface identified by **execution_id**. The first read
establishes a baseline and returns zero, including if native traffic
predates that read. A regular read does not move the baseline. A read
with reset enabled returns the current delta and advances the baseline
to the same sample. Reset does not change the kernel counters.

The fields match PasarGuard's interface directions: **uplink_bytes** is
native interface TX and **downlink_bytes** is native RX. Both zeros are
explicit in the typed result. Each generation has a separate baseline.
A stale execution ID cannot read or reset a newer generation. If the
native counters roll back, both directions rebase to that sample without
unsigned underflow.

HTTP uses the JSON flag **reset**. Protobuf uses the field
**reset_baseline**. The Go client supplies the same Boolean to both.
