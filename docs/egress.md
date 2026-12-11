# WireGuard Node egress probe

Set `-egress-url` on the daemon to an operator-controlled HTTP or HTTPS
endpoint and call `client.ProbeEgress(ctx, executionID)`. The default
probe device is the owned WireGuard interface for that execution. Set
`-egress-device` to measure a particular device instead. With no target,
the operation returns `egress_probe_disabled` and makes no outbound
request. The default timeout is five seconds (`-egress-timeout`).

A probe performs one HEAD request on a fresh socket bound to that device.
No proxy or redirect is used. Hostname resolution, when needed, uses the
host resolver and is not itself a measurement over that device. A valid
HTTP response of any status reports `reachable: true` and its status.
Connection, TLS and probe timeout failures report `reachable: false`
with no HTTP status. The result names the device and reports elapsed
nanoseconds and a Unix observation timestamp.

There are at most four concurrent requests in the daemon. An additional
request receives `egress_probe_busy`. Management is not held up by a
slow destination. Stop or replacement cancels probes for the ended
execution. Caller cancellation is an error, not an unreachable sample.
This measures the daemon's path, not whether arbitrary client traffic is
forwarded or translated by the host.

Use `POST /v1/egress/probe` with `execution_id` on the HTTP socket, or
`ProbeEgress` over gRPC. The Bridge returns the same typed result on both.
