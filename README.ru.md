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

## Быстрая установка

В Linux amd64 запустите установщик выпуска. Он проверит архив, загрузит автономный образ и запустит WireGuard Node через Docker Compose.

```bash
(f=$(mktemp) && trap 'rm -f "$f"' EXIT && curl -fsSL https://github.com/PapilioVPN/wireguard-node/releases/download/v1.0.0/wireguard-node-1.0.0-linux-amd64-install.sh -o "$f" && sudo bash "$f" --yes)
```

Закрытые сокеты, обновление, откат и запуск без Docker описаны в [руководстве по установке](docs/install.md).

## Участие в разработке

Перед началом работы прочтите [руководство для участников](CONTRIBUTING.md).

## Лицензия

[GNU General Public License version 3](LICENSE)
