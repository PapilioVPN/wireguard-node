#!/usr/bin/env bash
set -euo pipefail

older=$(realpath "${1:?pass the older full archive}")
archive=$(realpath "${2:?pass the new full archive}")
installer=${archive%.tar.gz}-install.sh
older_installer=${older%.tar.gz}-install.sh
fixture=$(mktemp -d)
destination=$fixture/install
hash=$(printf '%s' "$destination" | sha256sum)
project="papiliovpn-wireguard-node-${hash:0:12}"
socket=$destination/run/node.sock
version_of() {
  local name=${1##*/}
  name=${name#wireguard-node-}
  printf '%s\n' "${name%-linux-amd64.tar.gz}"
}
version=$(version_of "$archive")
old_version=$(version_of "$older")
test "$version" != "$old_version"

container_id() {
  docker ps --all --quiet --filter "label=com.docker.compose.project=$project"
}
cleanup() {
  local container
  container=$(container_id)
  if [[ -n $container ]]; then docker rm -f "$container" >/dev/null; fi
  find "$fixture" -depth -delete
}
trap cleanup EXIT

# Use an isolated container namespace for live interface tests. The shipped
# Compose model uses host networking for real host WireGuard installations.
mkdir "$destination"
cat > "$fixture/override.yml" <<'YAML'
services:
  wireguard-node:
    network_mode: none
    sysctls:
      net.ipv4.ip_forward: "1"
    labels:
      org.papiliovpn.smoke: preserved
YAML
install -m 0444 "$fixture/override.yml" "$destination/compose.override.yml"
args=(--yes --directory "$destination")
info_version() {
  curl -fsS --noproxy '*' --max-time 2 --unix-socket "$socket" http://localhost/v1/info | jq -er .node_version
}

for asset in "$archive" "$older"; do
  script=${asset%.tar.gz}-install.sh
  tar -xOzf "$asset" wireguard-node/install.sh | cmp "$script" -
  bash -n "$script"
done
bash "$older_installer" "${args[@]}" --archive "$older"
first=$(container_id)
test -n "$first"
test "$(info_version)" = "$old_version"
bash "$installer" "${args[@]}" --archive "$archive"
upgraded=$(container_id)
test -n "$upgraded" && test "$upgraded" != "$first"
test "$(info_version)" = "$version"
test "$(docker inspect --format '{{.HostConfig.RestartPolicy.Name}}' "$upgraded")" = unless-stopped
test "$(docker inspect --format '{{index .Config.Labels "org.papiliovpn.smoke"}}' "$upgraded")" = preserved
before=$(< "$destination/current")
bash "$installer" "${args[@]}" > "$fixture/fast.log"
grep -F 'No download needed' "$fixture/fast.log"
bash "$installer" "${args[@]}" --archive "$archive"
test "$(container_id)" = "$upgraded"
test "$(< "$destination/current")" = "$before"
test "$(stat -c '%a' "$destination/install.log")" = 600
test "$(stat -c '%a' "$destination/run")" = 700
# The process that owns the sockets keeps NET_ADMIN and drops bootstrap caps.
pid=$(docker inspect --format '{{.State.Pid}}' "$upgraded")
grep -q '^CapEff:[[:space:]]*0000000000001000$' "/proc/$pid/status"
GOWORK=off WIREGUARD_NODE_PACKAGE_GRPC_SOCKET="$destination/run/node-grpc.sock" \
  go test -count=1 -run '^TestPackagedTransports$' ./internal/grpcapi
docker restart "$upgraded" >/dev/null
for ((attempt=0; attempt<100; attempt++)); do
  if [[ $(info_version 2>/dev/null || true) == "$version" ]]; then break; fi
  sleep .05
done
test "$(info_version)" = "$version"

name=${archive##*/}
mkdir "$fixture/rejected"
rejected=$fixture/rejected/$name
ln -s "$archive" "$rejected"
printf '%064d  %s\n' 0 "$name" > "$rejected.sha256"
if bash "$installer" "${args[@]}" --archive "$rejected" > "$fixture/rejected.log" 2>&1; then
  printf 'Installer accepted an invalid checksum.\n' >&2
  exit 1
fi
grep -F 'SHA-256 mismatch' "$fixture/rejected.log"
test "$(container_id)" = "$upgraded"

# Simulate a bad change in the operator override during the next deployment.
# The installer must keep that file, but restore the verified override snapshot.
chmod u+w "$destination/compose.override.yml"
cat >> "$destination/compose.override.yml" <<'YAML'
    command: ["-invalid-flag"]
YAML
cp "$destination/compose.override.yml" "$fixture/broken-override.yml"
if bash "$installer" "${args[@]}" --archive "$archive" > "$fixture/broken.log" 2>&1; then
  printf 'Installer accepted a deployment that failed to start.\n' >&2
  exit 1
fi
grep -F 'Restoring the previous container configuration' "$fixture/broken.log"
test "$(< "$destination/current")" = "$before"
restored=$(container_id)
test -n "$restored"
test "$(info_version)" = "$version"
cmp "$fixture/broken-override.yml" "$destination/compose.override.yml"
cmp "$fixture/override.yml" "$destination/releases/$before/compose.override.yml"
printf 'WireGuard installer verified install, real version upgrade, idempotency, gRPC lifecycle, restart, checksum rejection and rollback.\n'
