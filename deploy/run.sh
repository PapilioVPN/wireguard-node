#!/usr/bin/env bash
set -euo pipefail

bundle=$(cd -- "$(dirname -- "$0")" && pwd -P)
runtime=${WIREGUARD_NODE_RUN_DIR:-${XDG_RUNTIME_DIR:-${XDG_STATE_HOME:-$HOME/.local/state}}/papiliovpn/wireguard-node}
[[ $runtime = /* ]] || { printf 'WIREGUARD_NODE_RUN_DIR must be absolute.\n' >&2; exit 1; }
if [[ ! -d $runtime ]]; then
  install -d -m 0700 -- "$runtime"
fi
exec "$bundle/bin/wireguard-node" \
  -socket "$runtime/node.sock" -grpc-socket "$runtime/node-grpc.sock" "$@"
