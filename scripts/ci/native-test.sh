#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
export GOWORK=off
exec unshare --user --map-root-user --net env WG_NODE_ROUTING_NATIVE=1 go test -race -count=1 ./internal/routing
