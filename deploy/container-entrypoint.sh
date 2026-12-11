#!/bin/sh
set -eu

# Docker starts the entrypoint as root. The daemon itself runs as the socket
# owner and keeps only NET_ADMIN for the Linux WireGuard management plane.
exec setpriv --reuid="${WIREGUARD_NODE_UID:-65532}" --regid="${WIREGUARD_NODE_GID:-65532}" \
  --clear-groups --inh-caps=-all,+net_admin --ambient-caps=-all,+net_admin \
  --bounding-set=-all,+net_admin --no-new-privs \
  /usr/local/bin/wireguard-node "$@"
