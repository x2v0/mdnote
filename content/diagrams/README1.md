# L\

Node.js (nodejs-mobile/JSC) + WebView + wta — системный дашборд для Android в APK.

## Что это

com.w2adash — приложение, которое:
- запускает Node.js-сервер внутри APK (JSC, не Termux)
- открывает WebView с HTML/JS/CSS клиентом
- показывает 8 main + 18 HW табов
- использует Toybox и Android API
- не требует Termux, Shizuku или root

## Быстрый старт

1. make test-quiet       — 347 passed
2. make stage            — staging в ~/tmp/w2a-stage
3. wta build -c wta.yaml — build APK
4. apksigner sign        — подпись
5. pm install            — установка (rish)
6. am start              — запуск (rish)

## Требования

- Android 6.0+ (Toybox, getprop, dumpsys)
- Termux (для разработки)
- Shizuku (для pm install, am start)

## Структура

index.js        — сервер (setup + HTML + handlers) ~1680
client/style.css — CSS (244)
client/app.js    — JS клиента (1907)
handlers/        — API endpoints
hw.js            — HW парсеры (18 табов)
test/            — 347 тестов
docs/            — документация

## Ключевые особенности

- Staging — в APK только *.js + client/ + icon (-8.5 MB)
- Template literal safety — 6 тестов
- ES2017/2018/2019 — acorn проверяет
- Toybox extras — uname, lscpu, vmstat, free, df
- Progress bars — battery, RAM, swap
- Raw - таблица — getprop/meminfo KEY/VALUE

## Версия

Текущий тег: v1.8.5

## Документация

- docs/ARCHITECTURE.md — архитектура
- docs/API.md         — REST API
- docs/CLIENT.md      — клиент
- docs/BUILD.md       — сборка
- docs/TESTING.md     — тесты
