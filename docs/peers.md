# Synchronize a managed peer roster

**POST /v1/peers/sync** and **SyncPeers** accept the current
**execution_id** and an explicit **roster** object with its peers. An
empty roster removes every managed peer. Omitting the roster is
invalid, not a clear operation. Each peer supplies its opaque ID,
public key and allowed IP prefixes for this interface.

The call is an authoritative update to the roster this execution owns.
Missing managed peers are removed, new peers are added and peers with
changed prefixes are updated. An equal roster performs no native peer
write. An unchanged peer retains its WireGuard handshake and counters.
Use the Node as the writer of record for this managed interface.
Unrelated external modifications to an already-owned link are not
periodically reconciled.

The result counts native additions, updates and removals, and lists
excluded IDs. The input follows the startup peer normalization rules,
including filtering allowed prefixes against the configured interface
subnets. Duplicate canonical keys across IDs or duplicate prefixes
across peers are rejected. An excluded peer is not in the resulting
authoritative roster. To keep peers whose IDs are not supplied, use a
targeted operation when that operation is available.

The execution ID does not change during sync. A mismatched ID cannot
change a newer generation. If a native multipart write fails, Node
observes the kernel and attempts to restore the previous acknowledged
roster using targeted writes. **peer_sync_failed** indicates a failed
sync with recovery. **peer_state_unknown** means the Node could not
establish the resulting roster. Send a new authoritative request to
reconcile it. Restoration is not a guarantee of preserved counters
for a peer already removed by a failed write.

A sample HTTP payload with an explicitly empty roster:

```json
{"execution_id":"11111111111111111111111111111111","roster":{"peers":[]}}
```

Use the actual execution ID observed from **Start** or **GetInfo**.
