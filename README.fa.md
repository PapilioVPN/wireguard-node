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

## نصب یک‌خطی

در Linux amd64 نصب‌کنندهٔ نسخه‌دار را اجرا کنید. نصب‌کننده صحت آرشیو را بررسی می‌کند، تصویر آفلاین را بارگذاری می‌کند و WireGuard Node را با Docker Compose بالا می‌آورد.

```bash
(f=$(mktemp) && trap 'rm -f "$f"' EXIT && curl -fsSL https://github.com/PapilioVPN/wireguard-node/releases/download/v1.0.0/wireguard-node-1.0.0-linux-amd64-install.sh -o "$f" && sudo bash "$f" --yes)
```

برای مسیر سوکت‌های خصوصی، ارتقا، بازگشت نسخه و اجرا بدون Docker، [راهنمای نصب](docs/install.md) را ببینید.

## مشارکت

برای مشارکت در WireGuard Node، [راهنمای مشارکت](CONTRIBUTING.md) را بخوانید.

## مجوز

[GNU General Public License version 3](LICENSE)

</div>
