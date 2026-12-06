# PLATFORM-SEAM: шов между UI и ОС

Статус: волна 1, проектирование. Автор: `arch-seam`. Вход: `docs/plan/LINUX-PORT.md`,
`docs/SPEC.md`, `docs/UI-NOTES.md`, код `internal/{win32,tray,hotkey,console,ui,config}`.
Документ отвечает на один вопрос: **как разрезать OS-интеграцию так, чтобы Windows
остался зелёным на каждом шаге, а Linux вставился без переписывания UI-логики.**
Выбор тулкита — не здесь, это `docs/design/ADR-001-ui-toolkit.md`.

## 0. Резюме

1. Вся OS-интеграция сегодня — 6 пакетов (`win32`, `tray`, `hotkey`, `console`,
   `config`, части `ui`), ~1.2 тыс. строк, и она **протекает в `ui` напрямую**: `app.go`
   зовёт `win32.CopyToClipboard`, `window.go` — `lxn/win` (`SetWindowLong`,
   `SetCursorPos`, `SetWindowPos`), `hooks.go` отдаёт наружу `*walk.MainWindow` и `HICON`.
2. Разрез делается по оси «эффект ОС», а не «виджет»: `internal/platform` описывает
   буфер, хоткей, трей, DPI/консоль, пути, иконки и 5 оконных операций; `walk`
   остаётся тулкитом `ui` и в `platform` не попадает ни одним типом.
3. Четыре пункта инвентаря — мёртвый код или отвергнутые подходы: `win32.RegisterGlobalHotkey`
   (hwnd-вариант) не вызывается нигде, `win32.EnablePerMonitorDPI` не вызывается
   (DPI делает манифест), `walk.NotifyIcon` и `getlantern/systray` не работают на
   Windows 11 (`UI-NOTES.md`). Судьба первых двух — шаги S3/S7; последние два не
   воскрешаем, у трея своя реализация.
4. Слой `platform` остаётся **без cgo**. Это единственная часть Linux-порта, которую
   можно собрать и проверить на этой машине: `GOOS=linux CGO_ENABLED=0 go build
   ./internal/platform/...`. Тулкит (`ui_linux`) — только CI, см. LINUX-PORT §2.

## 1. Инвентарь OS-зависимых возможностей

| # | Возможность | Код сегодня | Системный механизм | Потребитель |
|---|---|---|---|---|
| 1 | Буфер: запись | `win32.CopyToClipboard` (`clipboard.go:81`) | `OpenClipboard(0)` ×5 с паузой 20 мс, `EmptyClipboard`, `GlobalAlloc(GMEM_MOVEABLE)`, `SetClipboardData(CF_UNICODETEXT=13)` | `ui.copyCurrentPassword` (`app.go:345`), Fun-окно (`dialogs.go:382`) |
| 2 | Буфер: чтение | `win32.ReadClipboard` (`clipboard.go:96`) | `GetClipboardData`, `GlobalLock`, потолок 1 MiB UTF-16 (`maxClipboardChars`) | только `ClearClipboardIfEquals` |
| 3 | Буфер: очистка «если наш» | `win32.ClearClipboardIfEquals` (`clipboard.go:107`) | read → сравнение → `EmptyClipboard`; ошибки глотаются | `app.go:359` из `time.AfterFunc(TTL)` |
| 4 | Глобальный хоткей | `hotkey.Register` (`hotkey.go:50`) | выделенный locked OS-поток (`runtime.LockOSThread`), `RegisterHotKey(0,1,MOD_CONTROL\|MOD_ALT,'P')`, `GetMessageW`-цикл, `WM_HOTKEY=0x0312`, `PostThreadMessageW(WM_QUIT)` на `Close` | `main.go:79`, канал ёмкостью 1 |
| 5 | Хоткей (мёртвый дубль) | `win32.RegisterGlobalHotkey` (`win32/hotkey.go:28`) | тот же `RegisterHotKey`, но с `hwnd` | **никто** (только определение) |
| 6 | Трей: иконка | `tray.New` (`tray.go:161`) | `RegisterClassExW`+`CreateWindowExW`, `LoadIconFromICO` (`SM_CXSMICON=49`), `Shell_NotifyIconW(NIM_ADD)` с `NOTIFYICONDATAW` V4 | `main.go:49`, **до** создания окна |
| 7 | Трей: tooltip | `copyTip` (`tray.go:287`) | `NIF_TIP`, `szTip[128]` = `"pwdg "+Version` | — |
| 8 | Трей: клики/меню | `trayWndProc` (`tray.go:299`), `showMenu` (`tray.go:355`) | `WM_LBUTTONUP` → toggle, `WM_RBUTTONUP` → `CreatePopupMenu`/`AppendMenuW`/`TrackPopupMenu(TPM_RIGHTBUTTON\|RETURNCMD\|NONOTIFY)`, `WM_COMMAND` id 1001…1005 | `main.go:70` Handlers |
| 9 | Трей: живучесть | `tray.New`/`tray.add` | ретрай 3×150 мс, повторный `NIM_ADD` через 2 с, `RegisterWindowMessageW("TaskbarCreated")` → `add()` | `trayWndProc:305` |
| 10 | DPI-awareness | `pwdg.manifest`, `win32.EnablePerMonitorDPI` (`dpi.go:38`) | `SetProcessDpiAwarenessContext(-4)` → `shcore!SetProcessDpiAwareness(2)` → `SetProcessDPIAware` | манифест; **функция не вызывается** |
| 11 | Исключение из захвата | `win32.ExcludeFromCapture` (`capture.go:17`) | `SetWindowDisplayAffinity(hwnd, WDA_EXCLUDEFROMCAPTURE=0x11)` | `window.go:146`, обход `PWDG_ALLOW_CAPTURE=1` |
| 12 | Console attach | `console.Attach` (`console.go:35`) | `AttachConsole(-1)` → `AllocConsole`, `os.OpenFile("CONOUT$")`, guard `GetFileType` | `main.go:29,35` (CLI и `--version`) |
| 13 | Пути настроек | `config.Dir/Path` (`config.go:48,61`) | `os.Getenv("APPDATA")` + `pwdg\settings.json`, атомарно `tmp`+`rename`, 0600 | `config.Load/Save`, `ui.saveSettings` |
| 14 | Иконки | `main.go:22` `//go:embed icon/icon.ico`, `rsrc.syso`, `win32.LoadIconFromICOSize` (`win32/tray.go:55`) | разбор `ICONDIR` + `CreateIconFromResourceEx`; `WM_SETICON` + `walk.NewIconFromHICON` (`hooks.go:47`) | окно, заголовок, трей |
| 15 | Безрамочное окно | `stripWindowFrame` (`window.go:155`), `walk.NewMainWindow`, `win.SetMenu(hwnd,0)` | `GetWindowLong(GWL_STYLE)` снять `WS_CAPTION\|WS_SYSMENU\|WS_THICKFRAME\|WS_MINIMIZEBOX\|WS_MAXIMIZEBOX`, `SetWindowPos(SWP_FRAMECHANGED…)` | `buildWindow` |
| 16 | Drag окна | `onTitleBarMouseMove` (`window.go:261`) | `GetCursorPos` + `GetWindowRect` на mouse-down, `SetWindowPos(SWP_NOSIZE\|NOZORDER\|NOACTIVATE)` на move | ЛКМ по заголовку |
| 17 | Позиционирование попапа | `showThemePopup` (`theme_popup.go:154`) | `GetSystemMetrics(SM_CXSCREEN/SM_CYSCREEN)`, флип влево/вверх | кнопка «+» |
| 18 | Вывод на передний план | `Run`/`Show` (`app.go:188,204`) | `SetForegroundWindow(hwnd)` | трей, хоткей, старт |
| 19 | Модальные диалоги | `walk.MsgBox` (`dialogs.go:100`) | `MessageBox` (comctl32 v6 из `rsrc.syso`/`pwdg.manifest`) | ошибки настроек |
| 20 | Single instance | — | **нет** (`CreateMutex` отсутствует) | — |
| 21 | Автозапуск | — | **нет** (нет `Run`-ключа и `.desktop`) | — |

Следствия, которые нельзя потерять при переносе: (а) иконка трея создаётся **раньше**
окна (`main.go:47-57`, комментарий про `ERROR_ACCESS_DENIED`); (б) `-H=windowsgui`
в `build.bat:10` — причина существования п.12; (в) `Esc` — единственный вход в
«скрыть в трей», если трей недоступен (`UI-NOTES.md`, §Tray).

## 2. Контракты: что гарантируется, кто вызывает, что при отказе

**К1. `Clipboard.SetSecret(text string) error`.** Гарантия: при `nil` содержимое
буфера заменено целиком, владение памятью у ОС; при ошибке буфер не изменён.
Вызывает: `Copy`, трей «Generate & Copy», хоткей, клик по TON-адресу. Отказ:
`ui` не рисует вспышку `Palette.Success`, TTL не взводится, пользователю ничего не
показывается (поведение сегодняшнего `app.go:345` — сохраняем). Секрет не логируется
и не попадает в `settings.json` — это инвариант, а не пожелание.

**К2. `Clipboard.ReadText() (string, bool)`.** Только для сравнения; `false` = нет
текста либо нет доступа. Прямых вызовов из UI после миграции нет — остаётся ради
контрактных тестов и будущего «показать, что в буфере».

**К3. `Clipboard.ClearIfUnchanged(text string, notBefore time.Time) bool`.**
Гарантии: (1) чужой буфер не очищается никогда — сравнение обязательно; (2) при
`time.Now() < notBefore` — `false` без побочных эффектов (страховка от раннего
срабатывания таймера и от повторного взвода TTL); (3) `true` = буфер пуст (очищен или
уже был пуст); (4) не паникует и не блокирует дольше бюджета ретраев (~100 мс на
Windows: 5×20 мс, `clipboard.go:29`). Вызывает: `time.AfterFunc(TTL)` в `ui`
(`app.go:358`); таймер остаётся в `ui`, потому что это чистая логика и её можно
тестировать без ОС. Отказ: `false`, тишина. Текст передаётся аргументом, а не
хранится в синглтоне платформы: секрет не должен переживать вызов.

**К4. `RegisterHotkey(HotkeySpec) (Hotkey, error)`.** Гарантии: событие приходит,
когда приложение не в фокусе **и** когда открыт модальный диалог (сегодня это
свойство locked-thread реализации, `hotkey.go:55`); доставка неблокирующая, канал
ёмкостью 1 — нажатия схлопываются, UI обрабатывает последнее; после `Close` новых
значений нет, `Close` идемпотентен и не требует `hwnd`. Вызывает: `main.go:79`
(`Ctrl+Alt+P` → `Show` + `GenerateAndCopy`). Отказ: `ErrDenied` (комбинацию держит
другая программа), `ErrUnsupported` (Wayland без GlobalShortcuts portal),
`ErrUnavailable`. `main` обязан **залогировать** отказ, а не молчать, как сейчас.

**К5. `Host.NewTray(icon IconSet, tooltip string, menu []MenuItem) (Tray, error)`.**
Гарантии: после возврата иконка либо видима, либо вернулась ошибка (ретраи внутри:
3×150 мс + повтор через 2 с); ЛКМ = toggle окна, ПКМ = меню, действия меню
вызываются **в отдельной горутине**, никогда внутри оконной процедуры; после
перезапуска Explorer иконка восстанавливается без участия UI; `Dispose` снимает
иконку и уничтожает служебное окно, идемпотентен. Вызывает: `main.go:49`, **до**
`ui.NewApp` (контракт требует, чтобы реализация это допускала). Отказ: `nil, err`;
`main` пишет в stderr, окно живёт, `Esc` — единственный путь «в трей».

**К6. `Host.Prepare() error`.** DPI-awareness + консоль, один раз до создания окна,
идемпотентно. Windows: манифест уже даёт `permonitorv2`; функция вызывает
`EnablePerMonitorDPI` (сейчас мёртв) как страховку, ошибка — только в лог.
Linux: no-op (масштаб — дело тулкита). Вызывает: `main`.

**К7. `Window.ExcludeFromCapture() bool`.** Best effort: `false` = «не исключено»,
UI продолжает работу молча (так уже в `window.go:145`). X11/Wayland — честный
`false`: скрыть окно от чужого скриншотера на Linux нельзя (это факт для
`LINUX-CAPS.md`, не баг шва).

**К8. `Window.Foreground/MoveTo/CursorPos/ScreenRect`.** `MoveTo` двигает окно без
изменения размера и z-order; `Foreground` может быть отклонён (foreground-lock
Windows, фокус-кража в Wayland) — возвращает `bool`, UI не считает это ошибкой.
Вызывает: `Run`/`Show` (`app.go:188,204`), drag (`window.go:243-274`), клампинг
попапа (`theme_popup.go:150-167`).

**К9. `Paths.SettingsDir() (string, error)`.** Windows: `%APPDATA%\pwdg`; Linux:
`${XDG_CONFIG_HOME:-$HOME/.config}/pwdg`; каталог создаётся 0755. Гарантия: в файле
только настройки, запись атомарна (tmp+rename), режим 0600. Отказ (нет `APPDATA` и
нет `HOME`): `config.Load` → дефолты, `config.Save` → ошибка; UI её игнорирует,
поэтому `main`/логи должны хотя бы один раз сказать об этом.

**К10. `Host.NewTray`/`Window.SetIcon` + `IconSet`.** Гарантия: `SetIcon` ставит
big (32 px) и small (16 px) иконки и возвращает дескриптор малой для кастомного
заголовка; `0` = иконки нет, заголовок рисуется без неё (сегодня `titleX=8`,
`window.go:202-215`). Отказ: заголовок без иконки, окно работает.

## 3. Черновик Go-интерфейсов

```go
// Package platform declares the OS-dependent capabilities pwdg needs.
// Пакет не знает про walk, раскладку и пиксели виджетов: только эффекты ОС.
package platform

import (
	"errors"
	"time"
)

// Modifier — модификатор хоткея, не Win32-значение.
type Modifier uint8

const (
	ModCtrl Modifier = 1 << iota
	ModAlt
	ModShift
	ModSuper
)

// HotkeySpec — комбинация. Key — верхний регистр латиницы ('P').
type HotkeySpec struct {
	Mods Modifier
	Key  rune
}

// Hotkey: C() закрывается только после Close; Close идемпотентен.
type Hotkey interface {
	C() <-chan struct{}
	Close() error
}

// Clipboard — единственный путь к буферу обмена (К1–К3).
type Clipboard interface {
	SetSecret(text string) error
	ReadText() (text string, ok bool)
	ClearIfUnchanged(text string, notBefore time.Time) bool
}

// MenuItem — пункт меню трея. Separator игнорирует Label/ID.
type MenuItem struct {
	ID        string
	Label     string
	Separator bool
	Disabled  bool
}

// Tray — иконка лотка (К5). Создаётся до главного окна.
type Tray interface {
	SetTooltip(text string)
	SetMenu(items []MenuItem)
	Dispose() error
}

// WindowID — непрозрачный нативный идентификатор:
// HWND на Windows, XID на X11, 0 на Wayland.
type WindowID uintptr

// Rect — прямоугольник в физических пикселях экрана.
type Rect struct{ X, Y, W, H int }

// Window — то, что нельзя сделать средствами тулкита (К7, К8, К10).
type Window interface {
	ExcludeFromCapture() bool
	Foreground() bool
	MoveTo(x, y int) bool
	ScreenRect() (Rect, bool)
	CursorPos() (x, y int, ok bool)
	// SetIcon ставит big/small иконки; small != 0 — дескриптор для
	// кастомного заголовка (HICON на Windows).
	SetIcon(set IconSet) (small uintptr, err error)
}

// IconSet — иконки приложения в переносимом виде. ICO для Windows,
// PNG для остальных; отсутствующий вариант не ошибка.
type IconSet struct {
	ICO    []byte
	PNG16  []byte
	PNG32  []byte
	PNG48  []byte
	PNG256 []byte
}

// Paths — каталоги приложения (К9). Только настройки, никогда секреты.
type Paths interface {
	SettingsDir() (string, error)
}

// Host — агрегат возможностей; реализация выбирается build-тегом.
type Host interface {
	Prepare() error // DPI + консоль, идемпотентно, до создания окна
	Clipboard() Clipboard
	RegisterHotkey(spec HotkeySpec) (Hotkey, error)
	NewTray(icon IconSet, tooltip string, menu []MenuItem) (Tray, error)
	Window(id WindowID) Window
	Paths() Paths
	ScreenSize() (width, height int)
}

var (
	ErrUnsupported = errors.New("platform: unsupported on this system")
	ErrDenied      = errors.New("platform: denied by system")
	ErrUnavailable = errors.New("platform: unavailable")
)

// New выбирает реализацию: host_windows.go | host_linux.go | host_other.go.
func New() Host { return newHost() }
```

Правила для реализаций:

- `platform/win` **не импортирует `walk`** — только `golang.org/x/sys/windows`
  и `unsafe`; окно приходит как `WindowID`.
- `platform/linux` **не использует cgo** (см. §0.4); X11/Wayland/portal —
  через `x/sys/unix` или чистый Go.
- `platform` не импортирует `ui`, `config`, `core`, `theme`.
- Ошибки — только три sentinel'а выше; текст ошибки — по-английски (SPEC §0.6).

## 4. Package layout, build-теги, правило зависимостей

```
internal/platform/                 интерфейсы, ошибки, IconSet (без build-тегов, без OS-импортов)
  platform.go                      листинг §3
  host_windows.go   //go:build windows                  → return win.New()
  host_linux.go     //go:build linux                    → return linux.New()
  host_other.go     //go:build !windows && !linux       → Host-заглушка, ErrUnsupported
  contract_test.go                 тесты на фейках: буфер, TTL, «чужой буфер не трогаем»
internal/platform/win/
  host.go clipboard.go hotkey.go tray.go window.go display.go paths.go icons.go console.go
internal/platform/linux/           каркас: host.go + заглушки, ErrUnsupported до реализации
internal/ui/                       остаётся walk-пакетом; импортирует platform, core, theme, config
internal/config/                   импортирует platform (только Paths), иначе без изменений
```

Правило зависимостей (проверяется вручную, см. S8):

| Пакет | Может импортировать | Запрещено |
|---|---|---|
| `internal/ui` | `platform`, `core`, `theme`, `config`, `lxn/walk` | `win32`, `tray`, `hotkey`, `lxn/win`, `platform/win`, `platform/linux` |
| `internal/platform` | stdlib | `ui`, `config`, `core`, `theme`, `walk` |
| `internal/platform/win` | `x/sys/windows`, stdlib | `walk`, `ui`, `platform/linux` |
| `internal/platform/linux` | stdlib, `x/sys/unix`, чистый Go X11 | `walk`, `ui`, `platform/win`, cgo |
| `internal/config` | `platform`, stdlib | `ui`, `win32` |
| `main` | всё публичное | — |

Команда-детектор (в CI-шаг, когда появится S8):

```bash
go list -f '{{join .Imports "\n"}}' ./internal/ui | grep -E 'win32|tray|hotkey|lxn/win$' && exit 1
go list -f '{{join .Imports "\n"}}' ./internal/platform/win | grep 'lxn/walk' && exit 1
GOOS=linux CGO_ENABLED=0 go build ./internal/platform/...   # работает на этой машине
```

## 5. Что делать с walk-типами, которые протекают в `ui`

`walk` — это тулкит `ui`, а не платформа. Правило: **типы walk живут только внутри
`internal/ui`; наружу (в `platform`) уходит `uintptr`/`WindowID`.** Три конкретные
протечки и их судьба:

| Протечка | Сейчас | Решение |
|---|---|---|
| `App.mw *walk.MainWindow` | поле `App`, используется везде | остаётся; рядом `win platform.Window`, `winID platform.WindowID`, заполняются в `buildWindow` одной строкой `a.win = a.host.Window(platform.WindowID(mw.Handle()))` |
| `hooks.go:10 Form() *walk.MainWindow` | экспортируемый метод отдаёт walk наружу | **убрать из публичного API** (`form()`), внешних вызовов нет: `main.go` использует только `Show/Hide/Exit/...`. Это единственная точка, где walk утекал в API пакета |
| `hooks.go:47 SetWindowIcon(big, small uintptr)` | `HICON` в публичной сигнатуре, вызывается из `main` | заменить на `app.SetIconSet(platform.IconSet)`; внутри — `a.win.SetIcon(set)`, конвертация `HICON → *walk.Icon` в отдельном файле `internal/ui/titleicon_windows.go` (`//go:build windows`) и его Linux-двойнике. Walk-тип остаётся в `ui`, как и положено |
| `lxn/win` в `ui` (`window.go`, `theme_popup.go`) | `SetWindowLong`, `SetCursorPos`, `SetWindowPos`, `GetSystemMetrics`, `WM_SETICON` | все переезжают в `platform/win`; стиль окна (`stripWindowFrame`) уходит либо в тулкит-адаптер, либо в `platform` как `Window.SetFrameless(bool)` — метод добавляется в §3 на S5, если выбран второй вариант |
| `walk.NewIconFromHICON` | `hooks.go:62` | см. `titleicon_windows.go` |
| `walk.MsgBox` (`dialogs.go`) | нативное окно сообщений | остаётся в `ui` (это тулкит-диалог); Linux-аналог — в `ui_linux` |

Что **не** делается в этом документе: абстракция `ui.Backend` с `Button`/`Label`/
`Canvas`. Это шов тулкита, он относится к ADR-001; сделать его сейчас — значит
переписать ~2.3 тыс. строк `ui` без выигрыша для Linux. Пока `ui` остаётся
Windows-пакетом, а Linux получает свой `ui_linux` (или портированный `ui` на
выбранном тулките) — общими остаются `platform`, `core`, `theme`, `config`, `cli`.

## 6. Пошаговый план миграции (Windows зелёный после каждого шага)

Проверка каждого шага — ровно этот набор, локально на Windows:

```bat
gofmt -l internal\platform internal\ui internal\config
go vet ./...
go test ./...
go build -o dist\pwdg.exe .
GOOS=linux CGO_ENABLED=0 go build ./internal/platform/...   :: с S1; на S0 неприменима
```

| Шаг | Что меняется (файлы) | Windows-инвариант | Дни |
|---|---|---|---|
| **S0** | ничего; зафиксировать базовую линию: `go vet/test/build`, `dist\pwdg.exe --version` | поведение не трогаем | 0.5 |
| **S1** | создать `internal/platform/{platform.go,host_windows.go,host_linux.go,host_other.go}` и `internal/platform/win/*` как **тонкий адаптер** над существующими `win32`/`tray`/`hotkey`/`console`; `newHost()` на Windows возвращает адаптер | ни один вызов не меняется, адаптер делегирует в старый код | 1.0 |
| **S2** | буфер: `ui/app.go`, `ui/dialogs.go` → `a.host.Clipboard()`; `ClearClipboardIfEquals` получает `notBefore`; контрактный тест на фейке («чужой буфер не очищается», «до deadline — false») | тот же TTL 30 с, та же вспышка 0.9 с | 1.0 |
| **S3** | хоткей: `main.go` → `host.RegisterHotkey`; удалить мёртвый `win32.RegisterGlobalHotkey/UnregisterGlobalHotkey` и `win32.MOD_*` (S3 ломает только мёртвый код); ошибка регистрации логируется | `Ctrl+Alt+P` работает так же, включая модальные диалоги | 1.0 |
| **S4** | трей: `main.go` → `host.NewTray(iconSet, tooltip, items)`; `Handlers` → `[]MenuItem` + `OnToggle`; порядок «трей до окна» сохраняется | меню, ЛКМ-toggle, восстановление после Explorer, `Exit` | 1.5 |
| **S5** | оконные операции: `ui/window.go` (capture, foreground, drag), `ui/hooks.go`, `ui/theme_popup.go` (screen size) → `platform.Window`; `lxn/win` уходит из `ui`, кроме стиля окна; `SetWindowIcon` → `SetIconSet`; `titleicon_windows.go` | drag за заголовок, ✖, попап у края экрана, иконка в заголовке | 2.0 |
| **S6** | пути: `config.Dir` → `platform.Paths().SettingsDir()`; добавить `config_test.go` (round-trip, битый JSON, XDG-путь через подмену env); логировать ошибку `Save` в одном месте | `%APPDATA%\pwdg\settings.json` байт-в-байт | 1.0 |
| **S7** | `main.go` → `host.Prepare()` (DPI + `console.Attach`); `win32.EnablePerMonitorDPI` переезжает в `platform/win/display.go` и **вызывается**; `internal/console` удаляется | `--version` и CLI печатают в консоль, DPI не хуже манифеста | 0.5 |
| **S8** | гвардия зависимостей: команды из §4 в CI-шаг (правка CI — **вне этого документа**, задача `packaging-ci`); `go vet` уже ловит неиспользуемые импорты | сборка не меняется | 0.5 |
| **S9** | каркас `platform/linux`: `host.go` с `ErrUnsupported`, `paths.go` (XDG), `clipboard.go`/`hotkey.go`/`tray.go` — заглушки с явными ошибками; `GOOS=linux CGO_ENABLED=0 go build ./internal/platform/...` проходит | Windows не собирает linux-файлы (build-теги) | 1.0 |
| | **Итого** | | **10.0** |

Точки, где Windows может сломаться (и почему не сломается): S3 удаляет только
неиспользуемые символы (проверено: `RegisterGlobalHotkey` не вызывается нигде);
S4 меняет `tray.Handlers` — единственный вызов в `main.go`; S5 — самый рискованный,
поэтому `stripWindowFrame` и раскладка остаются нетронутыми, а меняется только
способ добраться до HWND; S7 не удаляет `pwdg.manifest` (он в `rsrc.syso`).

## 7. Оценка и риски

Итого 10 дней чистой работы + буфер 30–40 % → **13–14 дней** до состояния «Windows
на `platform`, Linux-слой компилируется без cgo». Реализация Linux-возможностей
(трей/hotkey/клипборд на X11/Wayland) в эту оценку **не входит** — это волна 2
(`linux-integration`), и её объём зависит от `LINUX-CAPS.md`.

| # | Риск | Вер. | Удар | Что делаем |
|---|---|---|---|---|
| R1 | S5 трогает самый связанный код (`window.go`, drag, попап) и ломает drag/✖ | средняя | высокий | делать S5 одним PR'ом без изменения геометрии; проверять по `UI-NOTES.md` §Geometry; откат = один commit |
| R2 | `ui` всё ещё держит `lxn/win` (стиль окна) → Linux-пакет `ui` не собирается | высокая | средний | принять: `ui` Windows-only до ADR-001; Linux получает `ui_linux`; шов к этому готов |
| R3 | Контракт трея требует «до окна» (Windows-квирк) и протекает в Linux | низкая | средний | зафиксировано в К5 как требование к реализации, а не к UI |
| R4 | TTL-очистка на X11/Wayland невозможна (нет чтения буфера без фокуса) | высокая | высокий | `ClearIfUnchanged` возвращает `false`; честная деградация + `pwdg --copy`, решение G1/D3 |
| R5 | Хоткей вне GNOME 48 на Wayland | высокая | высокий | `ErrUnsupported` → UI живёт без хоткея; бинд средствами DE на `pwdg --copy` |
| R6 | Иконки: `.ico` не нужен Linux, PNG ещё нет в репо | средняя | низкий | `IconSet` уже двухформатный; PNG-набор — задача `packaging-ci` |
| R7 | Нет тестов `config` сегодня; миграция путей может тихо сломать сохранение | средняя | средний | S6 добавляет тесты **до** смены `Dir()` |
| R8 | Два экземпляра приложения: второй молча теряет хоткей и рисует вторую иконку | средняя | низкий | зафиксировать как дефект (п.20); решение — G1, не шов |
| R9 | Оценка в днях сделана по коду, без Linux-прогона (нет WSL/Docker/gcc) | высокая | средний | все Linux-проверки — CI; локально проверяется только `platform` без cgo |

## 8. Вопросы к двери G1

1. **D2 (паритет).** Шов фиксирует поведение, но не пиксели. Подтверждаем:
   геометрия — в логических пикселях 96 DPI, шрифты (`Segoe UI`, `Consolas`)
   подставляются тулкитом, точное совпадение метрик не требуется?
2. **D3 (деградация).** Согласны, что `ClearIfUnchanged` на Wayland возвращает
   `false` (буфер не очищается), а хоткей без portal = `ErrUnsupported`, и это
   считается паритетом «с честной деградацией», а не дефектом?
3. **Единый `Host` vs отдельные сервисы.** Оставляем агрегат `platform.Host`
   (один `New()` на процесс) или внедряем сервисы по отдельности ради тестов?
   Рекомендация: агрегат + фейки в `contract_test.go`.
4. **Судьба `internal/console`.** Удаляем пакет (S7) или оставляем как обёртку
   над `platform.Prepare()` ради читаемости `main.go`?
5. **Single instance (п.20).** Вводим `platform.SingleInstance()` (мьютекс/DBus)
   в этот шов или оставляем как есть до релиза? Влияет на хоткей и трей при
   повторном запуске.
6. **Автозапуск (п.21).** Нужен ли `Path`-контракт для `~/.config/autostart/*.desktop`
   в волне 2, или старт в трее остаётся ручным?
7. **Границы `ui`.** Подтверждаем, что `internal/ui` остаётся Windows-пакетом, а
   Linux-UI — отдельный пакет на выбранном тулките (ADR-001), и общими остаются
   только `platform`/`core`/`theme`/`config`/`cli`?

## 9. Поправки по итогам реализации (lead)

**К5: у трея нет канала событий в черновике.** В §3 `Tray` объявляет только
`SetTooltip`/`SetMenu`/`Dispose`, но куда девать клик по пункту меню — не
сказано. Принято:

```go
type Tray interface {
    Events() <-chan TrayEvent   // меню или клик по иконке
    Dispose() error
}
type TrayEvent struct { MenuItemID string; Click TrayClick }
```

`SetTooltip` и `SetMenu` убраны как невостребованные (YAGNI): меню у Windows
статическое, подсказка задаётся при создании. Доставка неблокирующая — при
переполнении канала (16) новое событие отбрасывается, оконная процедура не
зависает.

**Windows-меню фиксировано.** `internal/tray` рисует попап из скомпилированных
подписей, поэтому адаптер принимает только канонический набор id
(`generate/toggle/settings/fun/exit`) и на любой другой набор возвращает
`ErrUnsupported` — падение на старте громкое, клик не теряется молча.
Динамическое меню появится вместе с Linux-реализацией (SNI), где оно нужно.

**К6/К7-К10 без изменений.** Трей-адаптер лежит в
`internal/platform/win/tray.go`, `main` разбирает события в `serveTray`.

**К6: `Prepare` не трогает консоль.** В черновике `Prepare` = DPI + `console.Attach`.
Для GUI-сборки (`-H=windowsgui`) `Attach` при отсутствии родительской консоли делает
`AllocConsole` — то есть открывает чёрное окно при каждом запуске из Explorer.
Принято: `Prepare` = только DPI-awareness; консоль подключает `main` и только на
CLI-путях (`--version`, аргументы), как и было до шва.

**К7/К8: окно реализовано, стиль окна остался в `ui`.** `platform/win/window.go`
делает `SetWindowDisplayAffinity`, `SetForegroundWindow`, `SetWindowPos`
(`NOSIZE|NOZORDER|NOACTIVATE`) и `GetWindowRect`/`GetCursorPos`; `ui` больше не
импортирует `lxn/win` для этих вызовов. Снятие рамки (`stripWindowFrame`) и
конвертация `HICON → *walk.Icon` остаются в `ui`: это не эффект ОС, а знание о
виджете, и на Linux аналога им нет (GTK сам делает undecorated). Метод
`Window.SetFrameless` не вводится.

**S5 разделён.** S5a (эффекты окна) — сделано. S5b (иконки через
`SetIcon(IconSet)`) — осталось: `SetIcon` пока возвращает `ErrUnsupported`, `main`
по-прежнему ставит иконки через `win32.LoadIconFromICOSize`.

**S5b и S8 закрыты (раунд 9).** `platform.Window.SetIcon(IconSet)` реализован
(`LoadIconFromICOSize` + `WM_SETICON` для big/small), `ui` больше не импортирует
`internal/win32` вообще: иконки, буфер, хоткей, трей и окно идут через шов, а
`HICON → *walk.Icon` остаётся внутри `ui` (это знание о виджете).

Правило зависимостей теперь проверяется машиной, а не глазами:
`architecture_test.go` парсит импорты `internal/ui` и `internal/platform` и падает
на запрещённых пакетах. Тест не зависит от GOOS (читает файлы как текст) и
проверен негативно: подложенный `_ "internal/win32"` роняет его с сообщением
«use platform.Window/Clipboard instead».

Итог по шву: **S0–S9 закрыты**, `ui` знает только `platform`, `core`, `theme`,
`config`, `walk` и `lxn/win` (последний — за снятие рамки окна и `HICON`, см. выше).
