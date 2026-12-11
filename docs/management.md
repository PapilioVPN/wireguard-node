# Additional WireGuard management reads

| Bridge call | HTTP | gRPC |
| --- | --- | --- |
| `ValidateConfig(ctx, req)` | POST /v1/validate | ValidateConfig |
| `InspectInterface(ctx, executionID)` | POST /v1/interface/inspect | InspectInterface |
| `ListPeers(ctx, executionID, page)` | POST /v1/peers/list | ListPeers |

`ValidateConfig` checks the same typed settings, routing syntax, and initial
peers as a fresh Start. It reports the effective name, port, public key,
eligible count, and excluded peer IDs. It makes no native changes and does
not promise that the host has an available port, routing policy, or WireGuard
capability. It does not disclose private keys or preshared keys.

`InspectInterface` reads the owned interface's actual public key, UDP port,
MTU, socket firewall mark and addresses. Use it when detecting native
configuration changes, including changes made outside Node. `Info` remains
the cheaper execution/status operation and does not read the WireGuard
configuration dump. The detailed operation reports kernel settings rather
than an assertion of a working data plane.

`ListPeers` returns observed native members correlated by public key with IDs
in the managed roster. It excludes foreign native peers and managed peers
not present in the sample. Each row includes the observed allowed prefixes,
endpoint, handshake, activity and raw TX/RX as uplink/downlink. A peer can
have an endpoint before it has completed a handshake. The read does not
reset billing or interface counters. If an external change adds more than
64 prefixes to one managed peer, the page reports `allowed_ips_truncated`.

Set `Limit` to 1–256, or omit it for 128. Pass `NextAfter` as `After` until it
is empty. Pages are in ascending peer ID order. A retained read is fresh
for up to one peer sampling interval and is invalidated on a managed roster
change. A change in `ObservedUnixNano` means the pages no longer come from
the same snapshot. A caller that needs a consistent traversal can discard
those pages and start over. The execution ID cannot target a replacement.
