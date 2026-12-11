# Install WireGuard Node

## One-click installation

On Linux amd64:

```bash
(f=$(mktemp) && trap 'rm -f "$f"' EXIT && curl -fsSL https://github.com/PapilioVPN/wireguard-node/releases/download/v1.0.0/wireguard-node-1.0.0-linux-amd64-install.sh -o "$f" && sudo bash "$f" --yes)
```

The full Linux amd64 package includes a versioned installer, Docker Compose
configuration and an offline container image. Linux supplies the WireGuard
kernel implementation. The image includes `wg` and `nft` for diagnostics
and managed NAT; Go is not needed on the target server.

### Offline setup or local build

Download the full archive, its SHA-256 file and the matching installer from
the [release](https://github.com/PapilioVPN/wireguard-node/releases/tag/v1.0.0).
Place them in the same directory and pass the archive with `--archive`.

To build it locally, use Go 1.27.3, Docker with Compose, `jq`, `wg`, `nft`,
and `setpriv` on a Linux amd64 builder. Then install from the extracted
versioned installer and the adjacent archive and checksum:

```bash
bundle=$(bash scripts/ci/package.sh)
sudo bash "${bundle%.tar.gz}-install.sh" --yes --archive "$bundle"
```

The default directory is `/opt/papiliovpn-wireguard-node`. Pass
`--directory /absolute/path` to use another directory. The installer checks
SHA-256 and the embedded image version, loads the image into local Docker,
and starts Compose with no pull. Missing Docker and Compose can be installed
as root on supported Linux distributions. On a prepared target, `--archive`
does not need the registries or package repositories.

The service uses the host network namespace so it can manage the host's
WireGuard interfaces. It does not publish a management TCP port. It drops
bootstrap privileges and keeps `NET_ADMIN`. The invoking user's private
socket directory contains `run/node.sock` and `run/node-grpc.sock`. With
`sudo` the daemon uses the original user's UID and GID. Direct root installs
use UID and GID 65532.
The installer checks readiness on those sockets and verifies the image ID.

## Upgrade and rollback

Run the new version's installer against the same directory. To reuse an
already healthy installation at that version, omit `--archive` on the
versioned installer. The operator's `compose.override.yml` is preserved.
If the candidate fails to start, the installer restores the prior image and
its last verified Compose settings. The current release changes only after
a successful readiness check. Check `install.log` for details.

The installer starts the management process, not a particular tunnel. As
with the native variant, reissue [Start](start.md) after replacing the daemon
if the interface should be running. Interface execution state is not replayed
by install, upgrade, or rollback.

## Run the native Linux amd64 package

Download the native archive and its SHA-256 file from the same release, or
build it from this checkout with Go 1.27.3. Go is not required on the machine
that runs the extracted package.

```bash
bundle=$(bash scripts/ci/package-native.sh)
(cd "$(dirname "$bundle")" && sha256sum -c "$(basename "$bundle").sha256")
destination=$(mktemp -d)
tar -xzf "$bundle" -C "$destination"
(cd "$destination/wireguard-node" && sha256sum -c MANIFEST.sha256)
sudo env WIREGUARD_NODE_RUN_DIR=/run/wireguard-node "$destination/wireguard-node/run.sh"
```

Linux supplies the WireGuard kernel implementation. Node needs permission
to manage interfaces in its Linux network namespace. Install `wg` for local
diagnostics and `nft` if you enable [IPv4 masquerade](routing.md). The native
archive contains the daemon and launcher, not kernel modules or Linux tools.

The launcher opens `node.sock` for HTTP and `node-grpc.sock` for gRPC in
its runtime directory. The directory must be owned by the daemon user and
have mode 0700. There is no management TCP listener. From another terminal:

```bash
sudo curl --unix-socket /run/wireguard-node/node.sock http://localhost/v1/info
```

A newly started daemon reports `started: false` until a caller makes a typed
[Start request](start.md). A graceful shutdown removes the owned execution.
A new process does not replay the last Start request.

## Verify the package locally

From the same checkout, after building the archive:

```bash
bash scripts/ci/smoke-native-bundle.sh "$bundle"
```

The smoke test checks the archive and file manifests, the embedded version,
and the private sockets in a disposable Linux network namespace.
