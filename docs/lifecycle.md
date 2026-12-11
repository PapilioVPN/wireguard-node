# WireGuard lifecycle

WireGuard Node manages one owned Linux interface per daemon. The command
takes distinct **-socket** and **-grpc-socket** paths. Their parent directories
must belong to the daemon user and have mode 0700. No management TCP
listener is opened.

| Operation | HTTP | gRPC |
| --- | --- | --- |
| Start or attach | POST /v1/start | Start |
| Observe the current execution | GET /v1/status | GetStatus |
| Stop the specified execution | POST /v1/stop | Stop |
| Validate without mutation | POST /v1/config/validate | ValidateConfig |

Start requires a base64-encoded WireGuard private key. The interface and
port default to **wg0** and **51820**. Addresses use CIDR notation with
the interface address retained. Optional initial peers carry public keys
and their allowed prefixes. Optional **keep_alive_seconds** sets the
lease duration. A matching Start refreshes the lease without replaying
initial peers. A zero lease disables automatic expiry.

A ready response includes the interface, index, execution ID and configured
listen port. It reports management readiness, not proof of a functioning
remote peer or internet route. Status distinguishes **stopped**, **ready** and
**degraded**. Stop accepts an **execution_id** in the request and rejects a
stale generation instead of stopping a newer one. A stopped Node accepts
a repeated Stop without creating or changing any link.

ValidateConfig performs the same input validation without opening an
interface or reserving its UDP port. A rejected config leaves an active
execution untouched. When native application fails after stopping the
previous interface, the daemon attempts to restore its accepted config
and initial peers as a new generation. This does not promise zero
downtime. Read Status after a failed or uncertain write. An interface the
daemon does not own is not adopted or deleted. State is not restored by
this lifecycle slice across a daemon restart.
