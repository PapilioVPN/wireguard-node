<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN WireGuard Node">
  </picture>
  <h1>WireGuard Node</h1>
  <p lang="en">Manage the Linux WireGuard interface through a private local API.</p>
  <p align="center">
    <strong lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</strong> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## Documentation

Read the [installation guide](docs/install.md), then see [start and attach](docs/start.md), [stop and status](docs/stop-info.md), [peer management](docs/peers.md), and [management reads](docs/management.md).

For runtime diagnostics and data-plane setup, see [traffic and accounting](docs/traffic.md), [runtime stats](docs/runtime.md), [logs](docs/logs.md), [egress](docs/egress.md), and [IPv4 routing](docs/routing.md).

## Native Installation

Build and verify the Linux amd64 package from this checkout, then start the daemon. The kernel provides WireGuard. The daemon opens separate private Unix sockets for HTTP and gRPC.

```bash
bundle=$(bash scripts/ci/package-native.sh)
(cd "$(dirname "$bundle")" && sha256sum -c "$(basename "$bundle").sha256")
destination=$(mktemp -d)
tar -xzf "$bundle" -C "$destination"
(cd "$destination/wireguard-node" && sha256sum -c MANIFEST.sha256)
sudo env WIREGUARD_NODE_RUN_DIR=/run/wireguard-node "$destination/wireguard-node/run.sh"
```

Use the [installation guide](docs/install.md) to check readiness and the [Start API](docs/start.md) to configure an interface.

## Contributors

Read the [contributing guide](CONTRIBUTING.md) to work on WireGuard Node.

## License

[GNU General Public License version 3](LICENSE)
