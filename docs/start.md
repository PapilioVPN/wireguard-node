# Start and attach

WireGuard Node manages one Linux WireGuard interface at a time. This
request manages the native interface, its addresses, and initial peers.
It can also opt into [IPv4 routing](routing.md) without taking over host
forwarding or firewall policy.

| Call | HTTP | gRPC |
| --- | --- | --- |
| Start or attach | POST /v1/start | Start |
| Observe an execution after Start | GET /v1/info | GetInfo |
| Stop an observed execution | POST /v1/stop | Stop |

The request contains a typed interface config, initial peers and optional
keep-alive seconds. It supplies the server private key and can supply a
shared preshared key for the initial peers. Defaults are the interface
**wg0**, UDP port **51820**, and the kernel MTU. An explicit MTU zero is
invalid. Initial peers are already scoped to this interface by the
caller. Start ignores them on healthy attach. A missing owned link is
recreated with the new request's initial peers. Startup exclusions are
reported by their caller-supplied IDs, not by their keys.

The result identifies the link by name, Linux index and execution ID.
**attached** means this request reused an existing healthy execution.
**started** reports managed-link readiness, not proof of a functioning
remote peer or internet route.

A request canceled before admission makes no native changes. A disconnected
caller does not abort an admitted Start. Read Info after an uncertain
request. The native wgctrl configuration call is synchronous and the
library does not expose a caller cancellation deadline. This is separate
from transport timeouts.

Invalid configuration does not replace a healthy execution. If a valid
replacement fails after the previous link is removed, Node attempts to
restore the old configuration and initial peers as a new execution.
This does not guarantee uninterrupted traffic. Foreign same-name links are
not adopted or deleted. Graceful process shutdown removes the owned link.

A positive lease has a five-second grace and is checked every five seconds,
as in the pinned reference. Active Start and Info calls maintain the
lease. A zero lease disables expiry.

Both management sockets must be in directories with mode 0700 owned by
the daemon process. The daemon does not open a TCP management listener.

See [Stop and Info](stop-info.md) for shutdown and version diagnostics.
