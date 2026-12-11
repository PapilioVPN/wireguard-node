#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
out=${1:-dist}
mkdir -p -- "$out"
out=$(cd -- "$out" && pwd -P)
work=$(mktemp -d)
image=''
cleanup() {
  if [[ -n $image ]]; then docker image rm "$image" >/dev/null 2>&1 || true; fi
  find "$work" -depth -delete
}
trap cleanup EXIT

native=$(bash scripts/ci/package-native.sh "$out")
bash scripts/ci/smoke-native-bundle.sh "$native" >&2
tar -xzf "$native" -C "$work"
app=$work/wireguard-node
version=$("$app/bin/wireguard-node" -version)
base="wireguard-node-$version-linux-amd64"
image="papiliovpn/wireguard-node:$version-${work##*.}"
registry="ghcr.io/papiliovpn/wireguard-node:$version"
installer="$base-install.sh"
mtime=$(git log -1 --format=%ct)

sed "s/^release_version='' .*/release_version='$version'/" install.sh > "$out/$installer"
chmod 0755 "$out/$installer"
bash -n "$out/$installer"
mkdir -p "$work/deploy"
install -m 0755 deploy/container-entrypoint.sh "$work/deploy/"
bash scripts/ci/container-runtime.sh "$work/runtime"
docker build -f deploy/Dockerfile --platform linux/amd64 -t "$image" \
  --label "org.opencontainers.image.source=https://github.com/PapilioVPN/wireguard-node" \
  --label "org.opencontainers.image.revision=$(git rev-parse HEAD)" \
  --label "org.opencontainers.image.version=$version" "$work" >&2
test "$(docker run --rm --network none --entrypoint /usr/local/bin/wireguard-node "$image" -version)" = "$version"
docker save -o "$app/image.tar" "$image"
printf '%s\n' "$image" > "$app/image-name"
install -m 0644 deploy/compose.yml "$app/compose.yml"
install -m 0755 "$out/$installer" "$app/install.sh"
printf 'WIREGUARD_NODE_IMAGE=%s\n' "$registry" > "$app/.env"

make_tar() {
  local destination=$1
  shift
  tar --format=gnu --sort=name --mtime="@$mtime" --owner=0 --group=0 --numeric-owner \
    -cf - -C "$work" "$@" | gzip -n > "$out/$destination"
}
make_tar "$base.tar.gz" wireguard-node/{bin/wireguard-node,compose.yml,.env,install.sh,image-name,image.tar,LICENSE}
make_tar "$base-compose.tar.gz" wireguard-node/{compose.yml,.env,LICENSE}
(
  cd "$out"
  for file in "$base.tar.gz" "$base-compose.tar.gz" "$installer"; do
    sha256sum "$file" > "$file.sha256"
  done
  sha256sum -c "$base-native.tar.gz.sha256" -c "$base.tar.gz.sha256" \
    -c "$base-compose.tar.gz.sha256" -c "$installer.sha256" >&2
)
if [[ -n ${GITHUB_OUTPUT:-} ]]; then
  printf 'name=%s\n' "$base" >> "$GITHUB_OUTPUT"
fi
printf '%s\n' "$out/$base.tar.gz"
