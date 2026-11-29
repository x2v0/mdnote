# RESURECT.md — DSH на Android + обход лимитов

> Прочитай этот файл, если контекст потерян. Все команды — в Termux (`~/`).

## 0. Что сделано (финал)

**DSH 0.2.3-alpha.2 полностью работает на Android/Termux**, собирается в GitHub Actions,
запускается **без ручных правок**:

```bash
cd ~/dsh-artifact
export DSH_HOME="$HOME/.dsh-sessions"
export DEEPSEEK_API_KEY="$(cat ~/.deepseek_key)"
node --import tsx/esm apps/cli/src/bin.ts web
```

**Все барьеры пройдены:**
- `esbuild` 4/4 ARM aarch64
- `rolldown` 2 ARM aarch64
- `require_builtin` ARM aarch64, product `require-builtin`, Android 30, NDK r27d
- `system.node` ARM aarch64, `bin/bionic/` path (патч в `flock.ts`)
- `fs-local`, `session-persistence`, `attachment` — `link→rename`/`copyFile` fallback на bionic
- `web` стартует, UI открывается, `turn` доходит до API DeepSeek (`QUOTA`/`AUTH` — ожидаемо)

## 1. Upstream-патчи (готовы, заблокированы)

`deepseek-ai/deepseek-harness` **отключил PR из форков**. Патчи лежат в `patches/upstream-*.patch`:

| Патч | Файл | Статус |
|---|---|---|
| `upstream-flock-bionic.patch` | `flock.ts`: `android → bin/bionic` + whitelist | готов |
| `upstream-fs-link-rename.patch` | `fsio.ts`: `link → rename` fallback | готов |
| `upstream-session-persistence-link-fallback.patch` | `index.ts`: `rename` + `EEXIST` | готов |
| `upstream-attachment-link-fallback.patch` | `store.ts`: `copyFile`/`rename` | готов |

Все 4 применены в `~/dsh-harness-fork` на ветке `android-bionic`.

## 2. **Следующий шаг: обход лимитов DeepSeek API** (в работе)

Официальный `api.deepseek.com` возвращает `QUOTA exhausted`. **Решение — локальный OpenAI-совместимый прокси** `http://127.0.0.1:7788/v1`.

**Сначала проверить, что мост работает:**
```bash
curl -s http://127.0.0.1:7788/v1/models | head -c 300
```

### Plan A — через `llm-pi-ai` (конфиг, быстро)

`llm-pi-ai` — upstream-плагин DSH с поддержкой `openai-completions`. В `cordis.yml` добавить route:
```yaml
- id: llm
  name: '@deepseek-ai/dsh-llm-pi-ai'
  config:
    providers:
      deepsick:
        displayName: Deepsick (WebView)
        api: openai-completions
        baseURL: http://127.0.0.1:7788/v1
        models:
          - id: deepseek-chat
            name: DeepSeek Chat
            contextWindow: 65536
            maxTokens: 4096
```

### Plan B — свой плагин `@deepseek-ai/dsh-llm-deepsick` (постоянно)

В `~/dsh-llm-deepsick`:
- `src/index.ts`: `export function apply(ctx, config)` + `ctx.llm.registerAdapter(['deepsick'], adapter)`.
- `package.json`: `main: "lib/index.js"`, `exports`, `peerDependencies`.
- `tsconfig.json`: `outDir: "./lib"`, без `paths`.
- Сборка: `pnpm exec tsc -b`.
- Подключение: symlink в `~/dsh-harness-fork/packages/llm/llm-deepsick` + `pnpm install`.
- `cordis.yml`: `- id: llm-deepsick`, `name: '@deepseek-ai/dsh-llm-deepsick'`.

**Контракт LLM-плагина** (из `llm-pi-ai/src/index.ts:176`):
```ts
export function apply(ctx: Context, config: Config): void {
  ctx.llm.registerAdapter(['deepsick'], adapter)
}
```

## 3. Ключевые файлы

| Путь | Назначение |
|---|---|
| `~/dsh-builder/` | Сборщик (YAML + scripts + patches) |
| `~/dsh-harness-fork/` | Форк DSH `0.2.3-alpha.2` + ветка `android-bionic` |
| `~/dsh-llm-deepsick/` | Плагин-провайдер (мост) |
| `~/dsh-final10/` | Артефакт (если не удалён) |
| `~/.deepseek_key` | Ключ (35 байт, без `\n`) |

## 4. Порядок продолжения

1. Проверить мост: `curl -s http://127.0.0.1:7788/v1/models`.
2. **Plan A**: найти `cordis.yml` (`grep -rn 'cordis' ~/dsh-harness-fork/apps/cli/src/bin.ts`), добавить route, перезапустить `web`.
3. **Plan B**: собрать плагин, symlink, `pnpm install`, route, `web`.
4. **Тест**: `123+456` → `579` (без QUOTA).

## 5. Правила

- #0: патчи через `python3 - << 'EOF'`.
- #1: `cd` первой строкой.
- #2: без regex, идемпотентно, бэкапы не коммитим.
- #3: диагностировать, не гадать.
- #12: текстовые файлы — `writelines` построчно.
- #555: всё в `~/`.
- GOAL #5: никаких prebuilt в репо.
- GOAL #7: патчи чистые, анкорные (в `patches/`).

## 6. Что НЕ в upstream

- `patch_flock_c.py` — `flock.c → fcntl()` (C-код, bionic).
- `patch_fiberstate.py` — `FiberState.ACTIVE → 2` (workaround).
- `build_system_node.py` — NDK r27d.
- `build_require_builtin.py` — NDK + `NARB_PRODUCT`.

---
**Начни с §0 и §2. Не гадай, диагностируй.**
