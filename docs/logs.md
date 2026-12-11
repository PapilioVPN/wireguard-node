# WireGuard Node logs

Use `client.OpenLogs(ctx, executionID)` to replay and follow a running
execution's Node diagnostics, then defer `stream.Close()`. Read one
`LogRecord` at a time with `stream.Next()`. Sequence numbers start at
one for each execution. A late reader begins at the oldest retained
record, at most 10,000 records back. Readers do not block operations or
share a cursor. A reader that falls behind the retained window receives
a Bridge API error with code `log_lag` instead of silently missing records.

This is the Node's in-memory diagnostic log, not the system journal or
WireGuard packet logging. It includes managed interface transitions and
peer operation summaries without emitting private keys, raw configuration
or native errors containing input. On Stop, replacement, lease expiry
or Node shutdown, current readers receive the terminal record and then
`io.EOF` if the transport stays connected. A new execution starts a new
log. Open on a stale execution is rejected. There is no replay across a
process restart.

The private transport operations are `GET /v1/logs?execution_id=...`
(NDJSON) and the gRPC server stream `OpenLogs`. A clean HTTP end has an
explicit end frame so it is distinct from an interrupted connection.
