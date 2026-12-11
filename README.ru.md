<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN WireGuard Node">
  </picture>
  <h1>WireGuard Node</h1>
  <p lang="ru">Управление интерфейсом WireGuard в Linux через закрытый локальный API.</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <a href="README.fa.md" lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</a> ·
    <strong lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</strong> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

## Документация

Начните с [руководства по установке](docs/install.md). Далее см. [запуск и повторное подключение](docs/start.md), [остановку и состояние](docs/stop-info.md), [управление пирами](docs/peers.md) и [чтение конфигурации](docs/management.md).

Для диагностики и настройки сети см. [учёт трафика](docs/traffic.md), [статистику процесса](docs/runtime.md), [журналы](docs/logs.md), [проверку исходящего доступа](docs/egress.md) и [маршрутизацию IPv4](docs/routing.md).

## Нативная установка

Соберите и проверьте пакет Linux amd64 из этого репозитория, затем запустите службу. WireGuard предоставляет ядро Linux. Служба открывает отдельные закрытые Unix-сокеты для HTTP и gRPC.

```bash
bundle=$(bash scripts/ci/package-native.sh)
(cd "$(dirname "$bundle")" && sha256sum -c "$(basename "$bundle").sha256")
destination=$(mktemp -d)
tar -xzf "$bundle" -C "$destination"
(cd "$destination/wireguard-node" && sha256sum -c MANIFEST.sha256)
sudo env WIREGUARD_NODE_RUN_DIR=/run/wireguard-node "$destination/wireguard-node/run.sh"
```

См. [руководство](docs/install.md) для проверки готовности и [API Start](docs/start.md) для настройки интерфейса.

## Участие в разработке

Перед началом работы прочтите [руководство для участников](CONTRIBUTING.md).

## Лицензия

[GNU General Public License version 3](LICENSE)
