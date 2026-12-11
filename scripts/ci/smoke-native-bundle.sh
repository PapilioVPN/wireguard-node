#!/usr/bin/env bash
set -euo pipefail

bundle=$(realpath "${1:?pass the native release archive}")
basename=${bundle##*/}
(cd "$(dirname "$bundle")" && sha256sum --strict -c "$basename.sha256")
work=$(mktemp -d)
trap 'find "$work" -depth -delete' EXIT
tar -xzf "$bundle" -C "$work"
app="$work/wireguard-node"
(cd "$app" && sha256sum --strict -c MANIFEST.sha256)
version=$("$app/bin/wireguard-node" -version)
test "$basename" = "wireguard-node-$version-linux-amd64-native.tar.gz"
unshare --user --map-root-user --net bash -euo pipefail -s -- "$app" "$work/run" "$version" <<'SMOKE'
app=$1
run=$2
version=$3
WG_NODE_LAUNCH_LOG="$run.log"
WIREGUARD_NODE_RUN_DIR="$run" "$app/run.sh" >"$WG_NODE_LAUNCH_LOG" 2>&1 &
pid=$!
trap 'kill -TERM "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true' EXIT
for ((attempt=0; attempt<100; attempt++)); do
  if [[ -S $run/node.sock && -S $run/node-grpc.sock ]]; then break; fi
  sleep .05
done
if [[ ! -S $run/node.sock || ! -S $run/node-grpc.sock ]]; then
  cat "$WG_NODE_LAUNCH_LOG" >&2
  exit 1
fi
test "$(stat -c %a "$run")" = 700
curl --max-time 2 -fsS --unix-socket "$run/node.sock" http://localhost/v1/info |
  jq -e --arg version "$version" '.node_version == $version and .started == false' >/dev/null
kill -TERM "$pid"
wait "$pid"
trap - EXIT
test ! -S "$run/node.sock" && test ! -S "$run/node-grpc.sock"
SMOKE
