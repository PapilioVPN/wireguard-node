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

## 一键安装

在 Linux amd64 上运行对应版本的安装程序。它会校验归档、导入离线镜像，并通过 Docker Compose 启动 WireGuard Node。

```bash
(f=$(mktemp) && trap 'rm -f "$f"' EXIT && curl -fsSL https://github.com/PapilioVPN/wireguard-node/releases/download/v1.0.0/wireguard-node-1.0.0-linux-amd64-install.sh -o "$f" && sudo bash "$f" --yes)
```

私有套接字、升级、回滚及不使用 Docker 的运行方法，请参阅[安装指南](docs/install.md)。

## 参与贡献

参与 WireGuard Node 开发前请阅读[贡献指南](CONTRIBUTING.md)。

## 许可证

[GNU General Public License version 3](LICENSE)
