#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
[[ $(uname -s)/$(uname -m) == Linux/x86_64 ]] || {
  printf 'The verified package platform is Linux amd64.\n' >&2
  exit 1
}
requested=${WIREGUARD_NODE_VERSION:-}
ldflags=()
if [[ -n $requested ]]; then
  [[ $requested =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$ ]]
  ldflags=(-ldflags "-X main.version=$requested")
fi
out=${1:-dist}
mkdir -p -- "$out"
out=$(cd -- "$out" && pwd -P)
work=$(mktemp -d)
trap 'find "$work" -depth -delete' EXIT
export GOWORK=off
app="$work/wireguard-node"
install -d -m 0755 "$app/bin"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false "${ldflags[@]}" \
  -o "$app/bin/wireguard-node" ./cmd/wireguard-node
version=$("$app/bin/wireguard-node" -version)
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$ ]]
if [[ -n $requested ]]; then test "$version" = "$requested"; fi
install -m 0755 deploy/run.sh "$app/run.sh"
install -m 0644 LICENSE "$app/LICENSE"
(
  cd "$app"
  sha256sum bin/wireguard-node run.sh LICENSE > MANIFEST.sha256
  chmod 0644 MANIFEST.sha256
)
base="wireguard-node-$version-linux-amd64-native.tar.gz"
mtime=$(git log -1 --format=%ct)
tar --format=gnu --sort=name --mtime="@$mtime" --mode='u+rwX,go+rX,go-w' \
  --owner=0 --group=0 --numeric-owner -cf - -C "$work" wireguard-node | gzip -n > "$out/$base"
(cd "$out" && sha256sum "$base" > "$base.sha256")
printf '%s\n' "$out/$base"
