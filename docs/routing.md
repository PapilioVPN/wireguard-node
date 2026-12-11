# WireGuard IPv4 forwarding and routing

Routing is opt-in per `Start`. The host must already have IPv4 forwarding
and a firewall policy that permits the intended forwarding path. Node
neither changes the global sysctl nor inserts rules into existing firewall
chains. A failed forwarding preflight returns `ipv4_forwarding_disabled`
before creating or replacing a link.

```go
req.Routing = &bridge.Routing{
    EgressInterface: "eth1",
    Masquerade:      true,
    Policy: &bridge.PolicyRoute{
        Table:    20101,
        Priority: 19001,
        Gateway:  netip.MustParseAddr("198.51.100.1"),
    },
}
started, err := client.Start(ctx, req)
```

Use a dedicated IPv4 table and an unused priority for policy routing.
`Gateway` may be omitted for an on-link default route. A nil `Policy`
leaves route selection to existing host rules. In that case the egress
interface scopes masquerade and does not by itself select the route.
Omitting `EgressInterface` selects an unambiguous default in the main
IPv4 table. No interface-name fallback is used if that lookup fails.

Masquerade is optional. It requires `nft` and uses one transactional
batch scoped to both the WireGuard ingress and the selected output
interface. Without it the original peer address is preserved and the
return path must already be routable. This operation manages IPv4 only.
WireGuard interface addresses and peers can still use IPv6 independently.

The `routing` data in Start and Info reports the applied selection at
activation, not a live reachability or audit result. Equal requests can
attach to an existing execution. A pre-existing policy resource is a
`routing_conflict`, not an object Node adopts. A failed replacement can
restore the previous config as a **new** execution, but there is no
uninterrupted traffic guarantee during rollback.

On normal Stop, lease expiry or graceful shutdown, Node removes its
routing resources and link. It preserves unrelated tables and does not
delete a foreign nft table that reuses the old table name. Netlink rule
and route cleanup matches the managed attributes and protocol `242`.
Treat that protocol and the selected table/priority as reserved for this
execution. A hard process kill can leave resources behind. A later
process does not take them over or remove unknown state automatically.
