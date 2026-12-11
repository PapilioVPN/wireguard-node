# Contributing to WireGuard Node

The daemon manages Linux kernel WireGuard. Build and verify this checkout
independently with the Go toolchain declared in **go.mod**.

```bash
export GOWORK=off
go mod tidy -diff
go vet ./...
go test -race -count=1 ./...
go build -race -o /tmp/wireguard-node ./cmd/wireguard-node
```

For native acceptance, run the companion Bridge integration runner against
that exact binary. The runner creates a disposable user/network namespace
and uses the actual kernel. See [Start and attach](docs/start.md) for the
implemented boundary.

To reproduce the attach health benchmark:

```bash
unshare --user --map-root-user --net env WG_NODE_NATIVE=1 GOMAXPROCS=2 \
  go test -run '^$' -bench BenchmarkAttachHealth -benchmem -count=5 ./internal/execution
```

Regenerate bindings using **bash scripts/ci/generate-grpc.sh** with protoc
32.1, protoc-gen-go 1.36.12, and protoc-gen-go-grpc 1.6.1.
