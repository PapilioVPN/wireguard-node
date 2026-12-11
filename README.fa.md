<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner.png">
    <img src="assets/banner-light.png" width="100%" alt="PapilioVPN WireGuard Node">
  </picture>
  <h1>WireGuard Node</h1>
  <p lang="fa" dir="rtl">مدیریت رابط WireGuard لینوکس از طریق API محلی و خصوصی.</p>
  <p align="center">
    <a href="README.md" lang="en"><img src="assets/flags/gb.svg" width="24" alt=""> English</a> ·
    <strong lang="fa"><img src="assets/flags/ir-lion-and-sun.svg" width="24" alt=""> فارسی</strong> ·
    <a href="README.ru.md" lang="ru"><img src="assets/flags/ru.svg" width="24" alt=""> Русский</a> ·
    <a href="README.zh-CN.md" lang="zh-CN"><img src="assets/flags/cn.svg" width="24" alt=""> 简体中文</a>
  </p>
</div>

<div dir="rtl" lang="fa">

## مستندات

از [راهنمای نصب](docs/install.md) شروع کنید و سپس مستندات [راه‌اندازی و اتصال مجدد](docs/start.md)، [توقف و وضعیت](docs/stop-info.md)، [مدیریت peerها](docs/peers.md) و [خواندن وضعیت مؤثر](docs/management.md) را ببینید.

برای عیب‌یابی و تنظیم مسیر داده، [ترافیک و محاسبهٔ مصرف](docs/traffic.md)، [آمار اجرا](docs/runtime.md)، [لاگ‌ها](docs/logs.md)، [آزمون خروجی](docs/egress.md) و [مسیریابی IPv4](docs/routing.md) را بخوانید.

## نصب بومی

بستهٔ Linux amd64 را از همین مخزن بسازید، صحت آن را بررسی کنید و سرویس را اجرا کنید. WireGuard را کرنل لینوکس فراهم می‌کند. سرویس برای HTTP و gRPC دو سوکت خصوصی جداگانه باز می‌کند.

```bash
bundle=$(bash scripts/ci/package-native.sh)
(cd "$(dirname "$bundle")" && sha256sum -c "$(basename "$bundle").sha256")
destination=$(mktemp -d)
tar -xzf "$bundle" -C "$destination"
(cd "$destination/wireguard-node" && sha256sum -c MANIFEST.sha256)
sudo env WIREGUARD_NODE_RUN_DIR=/run/wireguard-node "$destination/wireguard-node/run.sh"
```

برای بررسی آماده بودن سرویس، [راهنمای نصب](docs/install.md) را ببینید. برای پیکربندی رابط از [عملیات Start](docs/start.md) استفاده کنید.

## مشارکت

برای مشارکت در WireGuard Node، [راهنمای مشارکت](CONTRIBUTING.md) را بخوانید.

## مجوز

[GNU General Public License version 3](LICENSE)

</div>
