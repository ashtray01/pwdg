# pwdg — офлайн-генератор паролей и парольных фраз для Windows

Один `exe`, без установки, без сети и телеметрии. Пароли собираются локально на
криптостойком ГПСЧ (`crypto/rand`), версия — **27.2.3**.

![pwdg](scr/app.png)

## Возможности

**Генерация**
- Пароли 8–64 символа: `A-Z`, `a-z`, `0-9` и свои спецсимволы.
- Гарантия по одному символу из каждого включённого набора.
- Фильтр похожих символов `I l 1 | 0 o O` (отключается).
- Парольные фразы по словарю EFF (7776 слов), PIN-коды.
- Пресеты политик: NIST, Windows AD, PCI DSS, Legacy-Compat.
- Индикатор энтропии в битах и оценка времени перебора.

**Гигиена секретов**
- CSPRNG, никаких `math/rand`.
- Автоочистка буфера обмена через N секунд (только если там всё ещё наш пароль).
- Пароль скрыт точками; показать — зажать ЛКМ на строке пароля.
- Окно исключено из захвата экрана (`WDA_EXCLUDEFROMCAPTURE`).
- Пароли не пишутся ни на диск, ни в реестр, ни в логи.

**Скорость**
- Иконка в трее: ЛКМ — показать/скрыть, ПКМ — меню (Generate & Copy, Show/Hide,
  Settings, Fun, Exit). Крестик в заголовке закрывает приложение полностью,
  в трей окно убирается по <kbd>Esc</kbd>.
- Глобальный хоткей <kbd>Ctrl</kbd>+<kbd>Alt</kbd>+<kbd>P</kbd> — показать, сгенерировать, скопировать.
- <kbd>Ctrl</kbd>+<kbd>G</kbd> — генерация, <kbd>Ctrl</kbd>+<kbd>C</kbd> — копировать, <kbd>Esc</kbd> — в трей.
- Клик средней кнопкой мыши по окну — новый пароль по текущим настройкам.
- Наведение мыши на окно — пароль перегенерируется.
- После <kbd>Copy</kbd> пароль замирает на 3 секунды: мышь больше не может подменить
  то, что уже лежит в буфере обмена.
- После <kbd>Generate</kbd> (или <kbd>Ctrl</kbd>+<kbd>G</kbd>) перегенерация мышью
  заблокирована на 10 секунд.
- Трей: если иконка не появилась — запустите `pwdg.exe` не из папки OneDrive,
  облачные папки блокируют `Shell_NotifyIcon`.

**Ещё**
- 10 тем оформления, настройки сохраняются в `%APPDATA%\pwdg\settings.json`.
- CLI: `pwdg.exe --length 20 --count 5 --json`, `--passphrase`, `--pin`, `--entropy`, `--presets`.
- Генератор сертификатов X.509 (Ed25519 / ECDSA P-256) и пост-квантовых ключей ML-KEM-768 (FIPS 203, на будущее).

## Загрузка

Последний релиз — [v27.2.3](https://github.com/ashtray01/pwdg/releases/tag/v27.2.3):

| Платформа | Артефакт | Что внутри |
|---|---|---|
| Windows | `pwdg-27.2.3-win64.zip` | GUI без установки + CLI в одном `pwdg.exe` |
| Linux | `pwdg-27.2.3-linux-amd64.tar.gz` | CLI (генерация, passphrase, PIN, JSON); графическое окно — в работе |

`SHA256SUMS` приложен к релизу и покрывает оба архива. Все релизы — в разделе
[Releases](https://github.com/ashtray01/pwdg/releases).

Linux, после распаковки:

```bash
./pwdg --length 20 --count 3 --json
./pwdg --passphrase --words 6
```

Бинарник статический (`CGO_ENABLED=0`), зависимостей нет. Настройки на Linux
лежат в `${XDG_CONFIG_HOME:-~/.config}/pwdg/settings.json`.

## Веб-версия (PWA)

Каталог `web/` — тот же генератор для браузера и Android: ядро `internal/core`
компилируется в WebAssembly, отдельной JS-реализации нет. Работает офлайн после
первой загрузки, темы берутся из `internal/theme`.

```powershell
pwsh -File web/build.ps1                     # собирает web/pwdg.wasm
node web/test/bridge.test.mjs                # проверки моста (9 штук)
python -m http.server 8080 --directory web   # открыть http://localhost:8080
```

Публикация — workflow `.github/workflows/pages.yml` (GitHub Pages, артефакт
содержит хеш коммита в подвале страницы).

## Сборка из исходников
Нужен Go 1.26+:

```bat
build.bat
```

или вручную:

```bat
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w -H=windowsgui -X github.com/ashtray01/pwdg/internal/version.Value=27.2.3" -o dist\pwdg.exe .
```

Linux (только CLI):

```bash
CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w -X github.com/ashtray01/pwdg/internal/version.Value=27.2.3" -o pwdg .
```

Тесты: `go test ./...`

## Структура

```
main.go              точка входа: GUI по умолчанию, CLI при аргументах
internal/core/       генерация, энтропия, passphrase, PIN, пресеты
internal/theme/      10 палитр
internal/config/     settings.json
internal/ui/         окно walk, раскладка, диалоги
internal/win32/      буфер обмена, хоткеи, DPI, захват экрана, иконки
internal/pkcert/     сертификаты и ML-KEM
internal/cli/        консольный режим
docs/SPEC.md         контракт геометрии и API
```

## Python-легаси

Код версий 5.x (Python/Tkinter) сохранён в ветке `legacy-python` и помечен тегом `v5.12.0`.

## Лицензия

MIT — см. [LICENSE](LICENSE).
