# Stop and Info

**POST /v1/stop** and the **Stop** gRPC method accept **execution_id**
from the current execution. A successful HTTP stop returns **204**.
The Node removes the owned WireGuard link and cancels that execution's
lease before acknowledging. It does not configure or remove unrelated
same-name links. Retry with the same execution ID if the Node has stopped.
If a newer execution is active, the request returns **stale_execution**
without stopping it. A failure to remove an owned link returns
**stop_failed** and preserves the execution for a retry.

**GET /v1/info** and **GetInfo** report the Node version, whether its
interface is started, and its execution identity when known. A readiness
check is not a tunnel handshake.

**wireguard_tools_version** reports the optional WireGuard CLI version
while an execution is present. It is not the kernel module version and
is never required to start a tunnel. Detection is performed at daemon
startup. Restart the daemon to observe an upgrade to the optional tool.
