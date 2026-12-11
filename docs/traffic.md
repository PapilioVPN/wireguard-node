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

# Peer traffic and activity

The Go Bridge uses `client.PeerTraffic(ctx, executionID, peerID, reset)`
and `client.PeerActivity(ctx, executionID, peerID)` over either private
transport. The corresponding wire operations are **POST /v1/stats/peers**
and **GetPeerTraffic**, and **POST /v1/stats/peers/activity** and
**GetPeerActivity**.

Peer traffic uses sampled native WireGuard bytes (TX for uplink and RX
for downlink), not interface totals or application payload bytes. The
first peer sample includes bytes already counted by the kernel for that
peer. A reset returns the pending bytes before consuming them. It does
not change kernel counters, other peers' baselines, or online status.
An empty peer ID requests all unconsumed usage, including rows marked
`retired` for keys that were removed, replaced, or moved to another ID.
A named lookup only returns the current identity. Use an aggregate
read-and-reset periodically to consume retired rows.

Both operations share a device sample, refreshed every 10 seconds by
default. The interval is configurable with `-peer-sample-interval`.
Activity reports the last observed endpoint IP and timestamps as Unix
seconds (zero if unavailable). It is online when sampled bytes have
increased within the last 45 seconds. Handshake time is reported
separately and does not suppress new bytes. A missing peer is offline
with no endpoint. Results and counter baselines are local to the current
execution and are discarded on Stop or replacement. Pending bytes are
held in memory, not replayed after a daemon restart. Before a managed
peer is removed or transferred, the Node takes a final best-effort
sample. It cannot account for traffic that was never sampled or that
arrived after that read and before the kernel acknowledged the change.
