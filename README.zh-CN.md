<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN WireGuard Node">
  </picture>
  <h1>WireGuard Node</h1>
  <p lang="zh-CN">通过私有的本地 API 管理 Linux WireGuard 接口。</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <strong lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</strong>
  </p>
</div>

## 文档

请先阅读[安装指南](docs/install.md)，再查看[启动与重新连接](docs/start.md)、[停止与状态](docs/stop-info.md)、[对等端管理](docs/peers.md)和[管理查询](docs/management.md)。

运行诊断和数据路径配置请参阅[流量与计量](docs/traffic.md)、[运行时统计](docs/runtime.md)、[日志](docs/logs.md)、[出口探测](docs/egress.md)和 [IPv4 路由](docs/routing.md)。

## 原生安装

从本仓库构建并验证 Linux amd64 软件包，然后启动服务。WireGuard 由 Linux 内核提供。服务为 HTTP 和 gRPC 分别打开私有 Unix 套接字。

```bash
bundle=$(bash scripts/ci/package-native.sh)
(cd "$(dirname "$bundle")" && sha256sum -c "$(basename "$bundle").sha256")
destination=$(mktemp -d)
tar -xzf "$bundle" -C "$destination"
(cd "$destination/wireguard-node" && sha256sum -c MANIFEST.sha256)
sudo env WIREGUARD_NODE_RUN_DIR=/run/wireguard-node "$destination/wireguard-node/run.sh"
```

请参阅[安装指南](docs/install.md)检查服务状态，或通过 [Start API](docs/start.md) 配置接口。

## 参与贡献

参与 WireGuard Node 开发前请阅读[贡献指南](CONTRIBUTING.md)。

## 许可证

[GNU General Public License version 3](LICENSE)
