# Install WireGuard Node

## Run the native Linux amd64 package

Build the native archive from this checkout with Go 1.27.3. Go is not
required on the machine that runs the extracted package.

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
