# Contributing to WireGuard Node

The daemon manages Linux kernel WireGuard. Build and verify this checkout
independently with the Go toolchain declared in **go.mod**.

```bash
export GOWORK=off
go mod tidy -diff
go vet ./...
go test -race -count=1 ./...
go build -o /tmp/wireguard-node ./cmd/wireguard-node
```

For native acceptance, run the companion WireGuard Node Bridge test runner
with the absolute path to this binary. The runner creates a disposable
Linux user/network namespace and uses the real kernel, not a mock.

The daemon exposes HTTP and gRPC on separate Unix sockets in a directory
owned by the daemon user with mode 0700. The native integration test
exercises the management and tunnel paths without modifying the host network
namespace. See [the lifecycle contract](docs/lifecycle.md).

To regenerate the versioned gRPC bindings, run
**bash scripts/ci/generate-grpc.sh** with protoc 32.1,
protoc-gen-go 1.36.12, and protoc-gen-go-grpc 1.6.1.
