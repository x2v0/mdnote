# GOALS — mdnote Android APK

WebView + встроенный Go-сервер в APK. Образец: `~/gowrk/filestash` (упаковка), `~/w2a` (сборщик).
Package: `x2v0.mdnote`, порт: `8333`, Go-модуль: `github.com/x2v0/mdnote`.

## [x] Ребрендинг форка

Все upstream-ссылки (`LarsArtmann/mdnote` → `x2v0/mdnote`), `AUTHORS` указывает на upstream
`LarsArtmann/dynamic-markdown-site`. Коммит `3b4934b` в `main`.

## [x] Статический Go-бинарник (без prebuild)

**Открытие:** mdnote не использует CGO для тяжёлых библиотек. `go mod why` показал только
`runtime/cgo` + `net` — стандартная пара, при `CGO_ENABLED=0` `net` переключается на
чистый Go DNS. `prebuild/` с `.a`-файлами (как в filestash) **не нужен**.

Сборка:
```
CGO_ENABLED=0 GOOS=android GOARCH=arm64 \
  go build -trimpath -ldflags="-s -w" -o dist/mdnote ./cmd/mdnote
```

Результат: `dist/mdnote` — PIE, ARM aarch64, 41 MB (было 71 MB).

## [x] Разделение blob-драйверов через build tags

`internal/content/drivers.go` → `drivers_full.go` (тег `full_drivers`) + `drivers_minimal.go`
(по умолчанию только `fileblob` + `memblob`).

Экономия: −30 MB (S3 SDK + GCS SDK + gRPC убраны из APK-сборки).
Десктоп-сборка с облаком: `make full` → `dist/mdnote-full` (68 MB).

## [x] Android-каркас

- `android/app/src/main/AndroidManifest.xml` — `x2v0.mdnote`, `extractNativeLibs="true"`,
  `FOREGROUND_SERVICE_DATA_SYNC`, `POST_NOTIFICATIONS`, `<service .ServerService>`.
- `MainActivity.java` — WebView + polling до готовности сервера (15s timeout),
  `startForegroundService`.
- `ServerService.java` — foreground service, `exec` из `nativeLibraryDir`,
  `-root getExternalFilesDir("content")`, `-port 8333`, распаковка assets при первом старте.
- `res/values/strings.xml` — не используется (wta компилирует Java до генерации R.java).
  Строки захардкожены.

## [x] Makefile

Цели: `build`, `full`, `so`, `apk`, `install`, `clean`. См. `Makefile` в корне.

## [x] APK собран и работает

- `wta.yaml` — `type: custom`, `app.package: x2v0.mdnote`, `minApi: 26`, `targetApi: 34`.
- `make apk` → `build/mdnote.apk` (41 MB), `wta` → `aapt2`/`d8`/`apksigner`.
- Установлен на устройство, WebView поднялся на `127.0.0.1:8333`.
- Сервер стартует, статические страницы (`/`, `/healthz`, `/readyz`) отвечают 200.
- **Проверено:** `index.md` через rish → `content/` → browse рендерит markdown (`Home / index`,
  «Test Content», «1 min read», дата). Browse работает end-to-end.

## [ ] Вшить `test-content/` в APK (assets)

`ServerService.extractAssets` готов, но `test-content/` в `assets/` не положен. Нужно:
1. `cp -r test-content android/app/src/main/assets/content`
2. Проверить, поддерживает ли `wta` `-A <assets>` в `aapt2 link` (см. `~/w2a`).
   Если нет — патч в `~/w2a/internal/build/custom.go`.
3. `wta.yaml`: `custom.assets: "android/app/src/main/assets"`
4. `ServerService.java`: `"test-content"` → `"content"`.
5. `make apk` → self-contained APK.

## [ ] UX добавления контента

Сейчас единственный способ — `adb push` / Shizuku `rish` в
`/sdcard/Android/data/x2v0.mdnote/files/content/`. Для юзера нужно:
- кнопка «Import .md» → `ACTION_OPEN_DOCUMENT`;
- или «Open folder» → `ACTION_OPEN_DOCUMENT_TREE` с чтением через SAF в `fileblob`-путь.

## [ ] Уменьшение размера ниже 30 MB

41 MB — **floor для Go 1.27**. `crypto/internal/fips140` (34 MB unstripped) компилируется
всегда; `GOFIPS140=off` отключает только runtime-режим, но не код. См. proposal
golang/go#81639 (`GOFIPS140=disabled`, ещё не реализован).

Опции:
- (A) `-overlay` с заглушками `crypto/internal/fips140` — рискованно, ломает TLS-fallback,
  нужны тесты HTTPS.
- (B) Ждать Go 1.28 с `GOFIPS140=disabled`.
- (C) Принять 41 MB (Firefox Android ~80 MB для сравнения).

Текущий путь: (C), размерная оптимизация — после стабилизации.

## [ ] Дополнительно подрезать

- `d2` + `goja` (2.5 MB) — build tag `d2`, заглушка `diagrams_stub.go`.
- `grpc` + `gogo/protobuf` (1 MB) — проверить, что реально тянет (в minimal-сборке не должен).
- `sentry` + `otel` (0.4 MB) — тег `telemetry`.
- `mattn/go-runewidth` (2.2 MB) — через `charm.land/lipgloss` в `internal/container`.

Суммарно: ~6 MB. Реалистичный floor — ~35 MB.

## [ ] Release pipeline

- `wta build` с `-sign` + keystore для production APK.
- GitHub Actions: `make apk` на тег, аплоад APK в release assets.
- `.goreleaser.yml` — серверные бинарники (linux/amd64, linux/arm64) + APK.

## Структура (фактическая)

```
mdnote/
├── Makefile                    # build / full / so / apk / install / clean
├── wta.yaml                    # конфиг wta для APK
├── cmd/mdnote/main.go
├── internal/content/
│   ├── drivers_full.go         # //go:build full_drivers
│   └── drivers_minimal.go      # //go:build !full_drivers
├── android/app/src/main/
│   ├── AndroidManifest.xml
│   ├── java/x2v0/mdnote/
│   │   ├── MainActivity.java
│   │   └── ServerService.java
│   ├── jniLibs/arm64-v8a/
│   │   └── libmdnote-server.so   # make so
│   └── res/values/strings.xml
├── dist/
│   ├── mdnote                     # Android arm64 (41 MB)
│   └── mdnote-full                # linux/amd64 (68 MB, все драйверы)
├── build/
│   └── mdnote.apk                 # make apk
└── content/ , test-content/       # markdown-контент
```

## Правила

См. `RULES.md`. Python heredoc для правок (**#0**), `cd` первой строкой (**#1**), без regexp (**#2**),
один шаг — один вывод (**#5**), Termux/`~/` (**#555**).

## [~] Browse external files (SAF) — вне WebView sandbox

**Задача:** браузер в WebView должен показывать `.md` из внешней папки, выбранной
юзером через `ACTION_OPEN_DOCUMENT_TREE`, а не только из приватной
`getExternalFilesDir("content")`.

**Выбранный метод:** B1' — кастомный `gocloud.dev/blob` драйвер `safblob`
поверх Unix-сокета `@mdnote-saf` к Java-пиру (`ContentResolver` → байты).
Без JNI/C/NDK: `wta` собирает как есть.

**Обоснование:**
- README: точка расширения — `internal/content/blob.go` + `blob.OpenBucket(ctx, url)`
  (`blob.go:35`) и драйверы через blank import в `drivers_minimal.go` / `drivers_full.go`.
  Новый драйвер встаёт туда без правок `BlobRepository`, `container.go`, `config.go`.
- `-storage-url safblob://app/<percent-encoded-tree-uri>` заменяет `-root content`
  (внешняя папка — замена, не доп. корень).
- SAF read-only: `NewTypedWriter` / `Copy` / `Delete` → Unimplemented.
- Live: polling `ATTR` корня раз в 2s → mtime меняется → `repo.Refresh()`.

**Статус:**
- [x] Диагностика `gocloud.dev@v0.47.0/blob/driver`: `Bucket`, `Attributes`,
      `ListOptions`, `ListObject`, `ListPage`, `Reader`, `ReaderAttributes`,
      `ReaderOptions`, `SignedURLOptions` — поля сверены.
- [x] `internal/content/safblob/client.go` — RPC-клиент (`LIST`/`ATTR`/`READ`),
      216 строк. **Известный баг:** двойной `c.mu` в `request` + `list`/`readRange`
      → возможное перемешивание потока между горутинами. Исправить: `requestLocked`
      + методы держат лок один раз на весь обмен.
- [ ] `internal/content/safblob/bucket.go` — `driver.Bucket`. Набросок v1 написан,
      но **не финальный**. Известные баги: `errUnimplemented = gcerrors.Unimplemented`
      (код, не `error`) → нужен `gcerr.Newf`; `strings.NewReader(string(data))`
      не `io.ReadCloser` → `io.NopCloser(bytes.NewReader(data))`; `ListPaged` с `Prefix`
      клеит префикс неверно → нужен `LIST` по родителю + фильтр + key = Parent/Name.
- [ ] `internal/content/safblob/register.go` — `blob.DefaultURLMux().RegisterBucket`.
      **Открыто:** в `gocloud.dev@v0.47.0` интерфейс `Driver` **не в** `blob/driver/*.go`
      (grep `^type Driver interface` пуст). Найти, где регистрация в v0.47.0
      (`blob.URLMux` / `blob.Driver` в пакете `blob`), до реализации.
- [ ] `drivers_minimal.go` и `drivers_full.go`: `+ _ ".../safblob"`.
- [ ] `ServerService.java`: `LocalServerSocket("@mdnote-saf")` + обработчик
      `LIST`/`ATTR`/`READ` через `ContentResolver`/`DocumentFile`; запуск с
      `-storage-url safblob://app/<encoded>` вместо `-root`.
- [ ] `MainActivity.java`: overlay-FAB «Open folder» поверх WebView +
      `ACTION_OPEN_DOCUMENT_TREE` + `takePersistableUriPermission(READ)` +
      `SharedPreferences("saf_tree")` + перезапуск `ServerService`.
- [ ] Polling live-reload (`ATTR` root раз в 2s → `repo.Refresh()`).
- [ ] `make apk` + `unzip -l build/mdnote.apk | grep -E 'libmdnote-server'`;
      установка, выбрать папку, browse end-to-end.

**Открытые вопросы:**
- Где `driver.Driver` в `gocloud.dev@v0.47.0`? Проверить `blob`-пакет до `register.go`.
- SAF-write (импорт/редактирование) — отдельная задача в «UX добавления контента».
