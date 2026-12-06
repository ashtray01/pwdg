# Передача: состояние порта и что делать дальше

Дата: 2026-12-06. Автор: lead (оркестратор). Раундов работы: 10.
Статус: **Windows-шов закрыт, PWA собрана и проверена, Linux-десктоп — нет.**

## 1. Что готово и чем это подтверждено

| Блок | Состояние | Доказательство |
|---|---|---|
| Шов `internal/platform` (S0–S9) | закрыт | `go vet ./...`, `go test ./...`, `architecture_test.go` (негативно проверен) |
| Windows-приложение | работает как раньше, но без прямой Win32 в UI | exe собирается, запуск даёт окно с заголовком `pwdg 27.2.1` |
| Linux CLI | собирается | `GOOS=linux CGO_ENABLED=0 go build .` → 3,67 МБ, `go vet ./...` под Linux проходит |
| PWA (Android) | собрана, генерация через `internal/core` в WASM | `web/test/bridge.test.mjs` — 9 проверок |
| CI | написан, **не прогонялся** | `.github/workflows/build.yml`, `pages.yml` |

Команды, которыми это проверяется:

```powershell
pwsh -File web/build.ps1                     # wasm + wasm_exec.js
node web/test/bridge.test.mjs                # 9 проверок моста
go vet ./... ; go test ./... ; go build .     # Windows
$env:GOOS='linux'; $env:CGO_ENABLED='0'; go build ./...   # Linux-компиляция
```

## 2. Что не сделано (это и есть блокер)

1. **Linux-окно (волна 2).** Нет `ui_linux` на GTK4 и нет реализаций
   `platform/linux` для клипборда, хоткея, трея и окна. Сейчас `platform/linux`
   отдаёт `ErrUnsupported` на всё, кроме путей настроек.
2. **Деплой PWA** не проверен: workflow написан, но ни разу не запускался.
3. **Релиз Linux** (AppImage/.deb) не существует.

Почему: на этой машине WSL заблокирован (`WSL_E_ACCESS_DENIED`), Docker нет,
`gcc`/`clang`/`zig` и GTK4 отсутствуют, а песочница не пускает ни Chrome (нужны
именованные каналы), ни `Shell_NotifyIcon`. Любой cgo-код (Fyne/GTK4/Wails)
здесь не собрать и не увидеть. Написать 2 тыс. строк GTK4 без единой компиляции
означало бы отдать непроверяемый код — от этого я отказался.

## 3. Решения, которые нужны до старта волны 2

| # | Вопрос | Рекомендация | Что ломается при ошибке |
|---|---|---|---|
| D1 | Где собирать Linux | GitHub Actions + Ubuntu-VM для ручной приёмки | без VM приёмка только по CI-логам |
| D7 | Тулкит | GTK4 (`docs/design/ADR-001-ui-toolkit.md`, 8,5 недели), Wails — откат | переделка UI-слоя, −2…4 недели |
| D8 | Границы cgo | `platform/linux` без cgo; окно и `GdkClipboard` — `platform/linuxgtk` под `linux && cgo` | конфликт архитектуры и реализации |
| D3 | Деградации Wayland | `ClearIfUnchanged` → `false`, хоткей → `ErrUnsupported`, обход `pwdg --copy` | тихая потеря гигиены буфера |
| D5 | Origin PWA | отдельный домен лучше, чем общий `*.github.io` (общий `localStorage`) | supply-chain: origin = корень доверия |

Пока ответов не было, я принял как рабочие дефолты: D7 = GTK4, D8 = разделение
`platform/linux` (cgo-free) и `platform/linuxgtk` (cgo), D1 = GitHub Actions,
D6 = одна версия на все артефакты, D5 = Pages с CSP и хешем коммита. Всё это
зафиксировано в коде и документах, а не в переписке.

## 4. Первый прогон на машине с Linux

```bash
git clone https://github.com/ashtray01/pwdg && cd pwdg
go test ./... && go vet ./...
CGO_ENABLED=0 go build -o /tmp/pwdg .        # CLI, работает уже сейчас
/tmp/pwdg --length 20 --count 3 --json

# GTK4 для волны 2:
sudo apt install libgtk-4-dev pkg-config
go get github.com/diamondburned/gotk4/...    # версия — по ADR-001
```

Спайк G2 (по ADR-001): безрамочное окно + drag + одна тема + хоткей + copy,
артефакт с `ldd.txt` и скриншотами X11/Wayland. Это доказывает жизнеспособность
за 4 дня, до полного порта.

## 5. Где тонко (не наступить второй раз)

1. **`walk` заморожен**, `ui` остаётся Windows-пакетом под тегом `//go:build windows`; Linux получает отдельный `ui_linux`. Общими остаются `platform`, `core`, `theme`, `config`, `cli`, `version`.
2. **Не тащить `pkcert` в WASM**: +2 МБ ради функций, которых в вебе нет.
3. **`Prepare` не должен подключать консоль** в GUI-режиме — иначе чёрное окно.
4. **Версия только через `internal/version.Value`**, иначе `-X main.Version` молча перестанет работать.
5. **Правило зависимостей проверяется тестом** — если он упал, не отключать, а чинить импорт.
6. **Песочница этой машины**: `Start-Process` GUI-бинаря виснет без перенаправления stdio; Chrome падает на `mojo`; трей недоступен. Проверять UI только на обычном рабочем столе.

## 6. Что можно продолжать без ответов

- S9-добивка: `platform/linux` — пути (готово), затем X11-клипборд и хоткей на чистом Go (`jezek/xgb`) — компилируется без cgo, проверяется только `go build`/`go vet` под Linux.
- PWA: `--copy`-совместимость, экспорт/импорт настроек, `<meta theme-color>` по теме.
- Документация: README про Linux-статус, CHANGELOG.
