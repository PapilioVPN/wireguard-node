#!/usr/bin/env bash
set -euo pipefail

runtime=${1:?pass the runtime tree destination}
mkdir -p "$runtime"

add_tool() {
  local tool=$1 path=$2 source listing dep
  if ! source=$(command -v "$tool"); then
    printf 'Missing package build tool: %s\n' "$tool" >&2
    exit 1
  fi
  install -D -m 0755 "$source" "$runtime$path"
  if ! listing=$(LC_ALL=C ldd "$source" 2>&1); then
    if [[ "$listing" == *'not a dynamic executable'* || "$listing" == *'statically linked'* ]]; then return; fi
    printf 'Could not resolve runtime for %s: %s\n' "$tool" "$listing" >&2
    exit 1
  fi
  if [[ "$listing" == *'not found'* ]]; then
    printf 'Unresolved library for %s: %s\n' "$tool" "$listing" >&2
    exit 1
  fi
  while IFS= read -r dep; do
    test -f "$dep"
    install -D -m 0755 "$dep" "$runtime$dep"
  done < <(awk '$3 ~ /^\// {print $3} $1 ~ /^\// {print $1}' <<<"$listing")
}

add_tool sh /bin/sh
add_tool setpriv /usr/bin/setpriv
add_tool wg /usr/bin/wg
add_tool nft /usr/sbin/nft
install -D -m 0644 /etc/ssl/certs/ca-certificates.crt "$runtime/etc/ssl/certs/ca-certificates.crt"

# Preserve the build distribution's notices for the bundled user-space tools
# and shared libraries. No host configuration or private keys are packaged.
if command -v dpkg-query >/dev/null; then
  declare -A packages=()
  while IFS= read -r source; do
    relative=${source#"$runtime"}
    resolved=$(realpath "$relative" 2>/dev/null || true)
    while IFS= read -r owning; do
      for package in ${owning%%: *}; do
        packages[${package%%:*}]=1
      done
    done < <(dpkg-query -S -- "$relative" "$resolved" 2>/dev/null || true)
  done < <(find "$runtime" -type f -print)
  for package in dash util-linux wireguard-tools nftables ca-certificates libc6 "${!packages[@]}"; do
    notice=/usr/share/doc/$package/copyright
    if [[ -f "$notice" ]]; then
      install -D -m 0644 "$notice" "$runtime/usr/share/doc/$package/copyright"
    fi
  done
fi
