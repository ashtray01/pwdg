# Linux: что из поведения pwdg физически возможно (X11 / Wayland)

Статус: волна 1, исследование для двери G1. Автор: `linux-recon`.
Дата: 2026-12. Метод: чтение исходников композиторов и протоколов + официальная
документация; эмпирических прогонов на Linux не было (хост — Windows, WSL/Docker
недоступны, см. `docs/plan/LINUX-PORT.md` §2). Всё, что помечено «проверить в G2»,
требует живого запуска.

Целевые среды: X11 (любой DE), Wayland: GNOME 46/47, GNOME 48+, KDE Plasma 6,
sway, Hyprland. Поведение-эталон — `docs/SPEC.md` §2–3, `README.md`,
`docs/UI-NOTES.md`.

Обозначения: ✅ паритет, ⚠️ деградация/зависит от среды, ❌ невозможно.

## 0. Резюме

1. **Хоткей** — единственная фича, у которой есть официальный Wayland-путь:
   `org.freedesktop.portal.GlobalShortcuts`. Он есть в KDE Plasma 6 и GNOME 48+;
   в GNOME 46/47 и в sway его нет. XWayland-фолбэка для `XGrabKey` нет.
2. **Клипборд** — худшая зона. Mutter (GNOME) отклоняет `set_selection` от
   неfocused-клиента, поэтому «Generate & Copy» из трея/хоткея и автоочистка по
   TTL на GNOME Wayland не работают. KWin (KDE) фокус не проверяет — работает.
   Чтение/проверка «наш ли пароль» возможно только через `ext-data-control-v1`,
   которого в Mutter нет.
3. **Трей** — SNI есть нативно в KDE; в стоковом GNOME его нет вообще, нужен
   расширение AppIndicator (в Ubuntu включено по умолчанию, в Fedora — нет).
4. **Исключение из захвата** — аналога `WDA_EXCLUDEFROMCAPTURE` нет ни в X11, ни
   в Wayland-протоколах. Только KDE Plasma 6.6 даёт ручное правило окна
   «не захватывать»; приложение этого не контролирует.
5. **Безрамочное окно** — рисуется клиентом, drag через `xdg_toplevel.move`
   работает только по реальному input-серийнику; позиция окна (200,200) на
   Wayland не задаётся приложением.
6. **Шрифты** — Segoe UI/Consolas заменяются системными (Adwaita Sans, Noto Sans,
   DejaVu Sans Mono), метрики расходятся; геометрия в логических px сохраняется,
   текст может обрезаться.

## 1. Сводная матрица «поведение → среда»

| Поведение (SPEC) | X11 | GNOME 46/47 Wayland | GNOME 48+ Wayland | KDE Plasma 6 | sway | Hyprland |
|---|---|---|---|---|---|---|
| Глобальный `Ctrl+Alt+P` | ✅ `XGrabKey` | ❌ нет портала | ✅ портал + диалог | ✅ портал, без диалога | ❌ нет API | ✅ портал + `hyprland-global-shortcuts-v1` |
| Трей SNI + меню | ⚠️ только XEmbed (KDE/Xfce), в GNOME нет | ❌ без расширения | ❌ без расширения | ✅ нативно | ⚠️ только панель (waybar) | ⚠️ только панель |
| Copy из трея/хоткея без фокуса | ✅ | ❌ mutter отклоняет | ❌ mutter отклоняет | ✅ KWin принимает | ⚠️ зависит от serial | ⚠️ зависит от serial |
| Проверка «в буфере наш пароль» | ✅ `XGetSelectionOwner` | ❌ | ❌ | ✅ `ext-data-control` | ✅ `ext-data-control` | ✅ `ext-data-control` |
| Автоочистка по TTL | ✅ | ❌ нет фокуса → нет очистки | ❌ | ✅ | ⚠️ | ⚠️ |
| Исключение из захвата экрана | ❌ | ❌ | ❌ | ⚠️ только 6.6, правилом окна | ❌ | ❌ |
| Безрамочное окно + drag за заголовок | ✅ | ✅ | ✅ | ✅ | ⚠️ только floating | ⚠️ только floating |
| Размер 185×280 (логич. px) | ✅ | ✅ | ✅ | ✅ | ⚠️ тайлинг | ⚠️ |
| Позиция окна 200,200 | ✅ | ❌ композитор решает | ❌ | ⚠️ правило окна | ❌ | ❌ |
| `settings.json` в XDG-пути | ✅ (после правки `config.Dir`) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Автозапуск `.desktop` | ✅ | ✅ | ✅ | ✅ | ✅ (нестандартно) | ✅ (exec-once) |

## 2. Глобальный хоткей

### 2.1 X11

`XGrabKey(dpy, keycode, modifiers, root, owner_events, GrabModeAsync, GrabModeAsync)`
— пассивный грант на root-окно, работает без фокуса приложения; при конфликте
возвращает `BadAccess`, что даёт честный «хоткей занят». Это прямой аналог
`RegisterHotKey`, и текущий `internal/hotkey` логически переносится 1:1
(отдельный поток с `XNextEvent`/`XPending` вместо `GetMessage`).
См. [XGrabKey(3)](https://www.x.org/releases/X11R7.7/doc/man/man3/XGrabKey.3.xhtml).

### 2.2 Wayland: портал `GlobalShortcuts`

Композиторы не дают клиенту глобально грабить клавиши; единственный санкционированный
путь — `org.freedesktop.portal.GlobalShortcuts`: `CreateSession` → `BindShortcuts`
→ сигнал `Activated` ([документация портала](https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.GlobalShortcuts.html)).
Важные свойства:

- приложение обязано иметь portal identity — установленный `.desktop` с
  reverse-DNS id; иначе `BindShortcuts` отклоняется
  ([Electron: Usage on Linux](https://www.electronjs.org/docs/latest/api/global-shortcut));
- GNOME показывает разовый диалог согласия с предложенными акселераторами, KDE
  привязывает молча и показывает шорткат в System Settings → Shortcuts;
- привязки переживают перезапуск (ключ — identity приложения).

Поддержка по средам:

| Среда | Бэкенд | Статус |
|---|---|---|
| KDE Plasma 6.0+ | `xdg-desktop-portal-kde`, `src/globalshortcuts.cpp` | ✅ (в 6.0.1 чинили приём шорткатов в `BindShortcuts`) |
| GNOME 48+ | `xdg-desktop-portal-gnome` | ✅, впервые в GNOME 48 ([release notes](https://release.gnome.org/48/developers/)) |
| GNOME 46/47 | — | ❌ интерфейса нет; в 46 портала глобальных хоткеев ещё не существует |
| Hyprland | `xdg-desktop-portal-hyprland` | ✅, отдельно есть нативный `hyprland-global-shortcuts-v1` ([протокол](https://wayland.app/protocols/hyprland-global-shortcuts-v1), [v1.4.0](https://github.com/hyprwm/xdg-desktop-portal-hyprland/releases/tag/v1.4.0)) |
| sway / wlroots | `xdg-desktop-portal-wlr` | ❌ реализует только Screenshot и ScreenCast ([README](https://github.com/emersion/xdg-desktop-portal-wlr)); в wlroots нет протокола глобальных хоткеев, есть только противоположный `keyboard-shortcuts-inhibit` |

### 2.3 XWayland-фолбэк

`XGrabKey` из XWayland-приложения не работает: композитор отдаёт клавиатуру
X-серверу только при фокусе X11-окна, пассивный граб на root не срабатывает.
Это подтверждается и тем, что для активных grab'ов GNOME требует отдельного
сообщения `_XWAYLAND_MAY_GRAB_KEYBOARD`, а пассивные глобальные грабы не
поддерживаются вовсе ([SDL patch](https://git.eden-emu.dev/submodules-archive/SDL/commit/716e33f1067ec97577f89a8a7292ba0f6087b320.patch),
[типовой баг-репорт](https://github.com/openai/codex/issues/38126)). Вывод:
запуск pwdg как X11-приложения под XWayland возвращает клипборд-фолбэк (см. §3.4),
но **не** хоткей.

### 2.4 Практический вывод

На GNOME 46/47 и sway встроенный хоткей невозможен в принципе. Единственный
паритетный по смыслу обход — бинд средствами DE на `pwdg --copy` (§11), что
требует ручной настройки пользователем.

## 3. Буфер обмена

### 3.1 Запись без фокуса

- **X11**: `XSetSelectionOwner` не требует фокуса; клиент может стать владельцем
  `CLIPBOARD` в любой момент. Данные отдаются по запросу, пока процесс жив
  ([XSetSelectionOwner(3)](https://www.x.org/releases/X11R7.7/doc/man/man3/XSetSelectionOwner.3.xhtml)).
- **Wayland, GNOME/Mutter**: `data_device_set_selection` в
  `meta-wayland-data-device.c` содержит явную проверку
  `if (wl_resource_get_client (resource) != data_device->focus_client) { cancel; return; }`
  — неfocused-клиент не может выставить selection, source отменяется
  ([исходник](https://gitlab.gnome.org/GNOME/mutter/-/blob/main/src/wayland/meta-wayland-data-device.c)).
  Это ключевой факт: «Generate & Copy» из трея/хоткея, пока фокус в другом окне,
  на GNOME не сработает.
- **Wayland, KWin**: `DataDeviceInterfacePrivate::data_device_set_selection`
  проверяет только тип source (не DnD) и порядок serial; проверки фокуса нет
  ([datadevice.cpp](https://invent.kde.org/plasma/kwin/-/blob/master/src/wayland/datadevice.cpp)).
  На KDE запись из фона работает.
- **sway/Hyprland**: wlroots валидирует serial через
  `wlr_seat_client_validate_event_serial` и отбрасывает «более старый» serial;
  клиент, который ни разу не получал ввода, serial'а не имеет. На практике
  GUI-инстанс pwdg, один раз бывший в фокусе, обычно может писать, но гарантии
  нет — проверять в G2 ([wlr_data_device.c](https://gitlab.freedesktop.org/wlroots/wlroots/-/raw/master/types/data_device/wlr_data_device.c)).

Про `mutter!5130`: это MR «Support more than one wl_data_device», он правит
drag-focus и выдачу data offer нескольким устройствам, **но не снимает** проверку
фокуса для `set_selection` (в патче этой строки нет). Нельзя рассчитывать, что
он «включает клипборд из фона» ([MR 5130](https://gitlab.gnome.org/GNOME/mutter/-/merge_requests/5130)).

### 3.2 Чтение и проверка «в буфере всё ещё наш пароль»

- **X11**: `XGetSelectionOwner(CLIPBOARD)` — дешёвая и надёжная проверка
  владельца без чтения содержимого; `XConvertSelection` — чтение. Работает без
  фокуса.
- **Wayland core**: событие `wl_data_device.selection` доставляется клиенту
  «непосредственно перед получением клавиатурного фокуса и когда новый selection
  выставлен, пока клиент в фокусе»; offer живёт до потери фокуса
  ([wl_data_device.selection](https://wayland.app/protocols/wayland#wl_data_device:event:selection)).
  Значит, без фокуса прочитать чужой/свой клипборд нельзя.
- **data-control**: протоколы `ext-data-control-v1` (staging, замена
  `wlr-data-control-unstable-v1`) дают привилегированному клиенту читать и
  выставлять selection без фокуса ([ext-data-control-v1](https://wayland.app/protocols/ext-data-control-v1),
  [wlr-data-control](https://wayland.app/protocols/wlr-data-control-unstable-v1),
  последний помечен deprecated). Реализации: KWin (`datacontroldevice_v1.cpp`),
  wlroots-композиторы. **Mutter не реализует ни тот, ни другой** — поэтому в
  GNOME нет и сторонних clipboard-менеджеров (все они extensions Shell'а).
  Проверка на живых системах: `wayland-info | grep data_control`.

Следствие: на KDE/sway/Hyprland pwdg может реализовать клиент `ext-data-control`
и честно проверять/очищать буфер; на GNOME — нет.

### 3.3 XWayland как фолбэк для клипборда

X11-клиент под XWayland владеет X-selection, а композитор мостит её в Wayland.
KWin явно разрешает X11-клиенту выставлять клипборд без фокуса XWayland (это
зафиксировано в коммите, который «aligns primary selection policies with the
clipboard policies», где удалена проверка «clipboard is only allowed to be
acquired when Xwayland has focus») — [commit](https://invent.kde.org/plasma/kwin/-/commit/fefcf043afb8d62c243c231ca4fbdb8f46e70504.patch).
В Mutter управление X11-selection вынесено в `MetaSelection`
([mutter](https://git.subgraph.com/isa/mutter/commits/commit/17d00d49d4)),
поэтому X11-путь там тоже не упирается в `focus_client` Wayland-клиента.

Вывод: сборка/запуск pwdg как X11-приложения (`GDK_BACKEND=x11` или аналог
тулкита) — реальный, хотя и не гарантированный, способ вернуть «copy из фона» и
TTL на GNOME. Это аргумент для ADR-001: тулкит должен уметь X11-бэкенд.
Проверить в G2 на GNOME 46/48.

### 3.4 `wl-copy`/`xclip`/`xsel` как внешний фолбэк

`wl-copy` по умолчанию форкается и живёт в фоне, обслуживая запросы; при
отсутствии data-control он «поднимает крошечную прозрачную поверхность», чтобы
получить фокус, и в некоторых композиторах это приводит к зависанию, если фокус
не дают ([wl-copy(1), BUGS](https://man.archlinux.org/man/extra/wl-clipboard/wl-copy.1.en)).
То есть внешняя утилита не отменяет ограничение, а обходит его хаком с фокусом.
`xclip`/`xsel` — X11-only, под Wayland работают только через XWayland и наследуют
поведение X11-клиента.

### 3.5 TTL и менеджеры клипборда

- X11/KDE: очистка по таймеру возможна (владелец может снять selection).
- GNOME: очистка в момент TTL тоже требует `set_selection`, а приложение уже не
  в фокусе → **автоочистка не выполняется**. Это не косметика, а потеря
  security-обещания из README.
- Менеджеры истории (Klipper и т.п.) могут сохранить пароль независимо от
  очистки. Единственный сигнал — MIME `x-kde-passwordManagerHint`, который
  `wl-copy --sensitive` и выставляет; в GNOME менеджера по умолчанию нет
  ([wl-copy(1)](https://man.archlinux.org/man/extra/wl-clipboard/wl-copy.1.en)).
- Портал `org.freedesktop.portal.Clipboard` существует, но работает только внутри
  сессий RemoteDesktop/InputCapture и для pwdg неприменим
  ([документация](https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.Clipboard.html)).

## 4. Трей

- Стандарт — StatusNotifierItem/KStatusNotifierItem поверх D-Bus
  ([спецификация](https://specifications.freedesktop.org/status-notifier-item/latest-single/)),
  плюс `com.canonical.dbusmenu` для меню.
- **KDE Plasma 6** — нативная поддержка, ничего делать не нужно.
- **GNOME** — SNI нет в Shell; нужен extension
  [AppIndicator/KStatusNotifierItem](https://github.com/ubuntu/gnome-shell-extension-appindicator).
  В Ubuntu он включён по умолчанию, в Fedora/стоковом GNOME — нет. Без
  расширения пользователь не видит ни иконки, ни меню: «Generate & Copy»,
  «Show/Hide», «Exit» из трея недоступны, остаётся только окно.
- **XEmbed-легаси** (старый systray): в Plasma мостится компонентом
  `xembed-sni-proxy`, в GNOME не поддерживается с 3.26. Полагаться на него нельзя.
- В Wayland нет способа узнать глобальную позицию курсора для позиционирования
  меню — меню SNI рисует сама панель (это плюс: не нужно `TrackPopupMenu`).
- Итог: на стоковом GNOME «приложение в трее» не существует как понятие. Это
  вторая по важности деградация после клипборда.

## 5. Исключение окна из захвата экрана

- Windows: `SetWindowDisplayAffinity(WDA_EXCLUDEFROMCAPTURE)`
  ([Microsoft](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowdisplayaffinity)).
- **X11**: аналога нет. Любой клиент с `XGetImage`/XSHM (ffmpeg `x11grab`, OBS,
  `import`) читает root-окно и получает пиксели pwdg; «не захватывать» —
  свойство не существует, `XSecurity` решает другую задачу (доступ к серверу).
- **Wayland**: клиентского протокола нет. Захват идёт через
  `org.freedesktop.portal.ScreenCast` + PipeWire, источник выбирает пользователь
  в диалоге; приложение не может спрятать своё окно
  ([ScreenCast portal](https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.ScreenCast.html)).
  `wp-security-context` изолирует клиента в отдельном композиторе — это не
  исключение из захвата.
- **KDE Plasma 6.6** добавил исключение окна из screencast: свойство
  `ExcludeFromCapture`, включается из контекстного меню заголовка, Task Manager
  или правилом окна; транзитивные окна исключаются рекурсивно
  ([KWin MR !8442](https://invent.kde.org/plasma/kwin/-/merge_requests/8442),
  [KDE blog](https://blogs.kde.org/2025/11/22/this-week-in-plasma-ui-and-performance-improvements/)).
  Это **пользовательское** действие, API для приложения нет; но правило окна по
  `app_id` можно один раз завести и оно будет применяться всегда.
- Отдельно: KWin умеет скрывать окна **самого запрашивающего** приложение из его
  же screencast ([MR !8338](https://invent.kde.org/plasma/kwin/-/merge_requests/8338)),
  для pwdg это нерелевантно.
- Вывод: обещание README «окно исключено из захвата» на Linux не воспроизводимо
  как поведение приложения. Максимум — документация «на KDE 6.6 добавьте правило».

## 6. Безрамочное окно и перетаскивание

- Безрамочность на Wayland = client-side decorations: приложение само рисует
  заголовок (что pwdg и делает). Запросить CSD можно через
  `zxdg_decoration_manager_v1`; часть композиторов может настоять на SSD.
- `xdg_toplevel.move(seat, serial)`: «request must be used in response to some
  sort of user action like a button press… the server may ignore move requests…
  if the passed serial is no longer valid»
  ([xdg-shell](https://wayland.app/protocols/xdg-shell#xdg_toplevel:request:move)).
  Практически: обработчик нажатия на заголовок получает serial из
  `wl_pointer.button` и сразу вызывает `move` — это работает в GNOME, KDE,
  Hyprland; в тайлящем sway перетаскивание имеет смысл только для floating-окон.
  Программно «подвинуть окно» нельзя.
- **Позиция окна**: в xdg-shell нет запроса «поставить в (200,200)». Композитор
  размещает сам; KWin позволяет задать позицию правилом окна, GNOME — нет.
  Паритет по `SPEC.md` «окно 200,200 по умолчанию» на Wayland недостижим.
- **Размер**: `set_min_size`/`set_max_size` — лишь пожелание; композитор может
  проигнорировать (тайлинг). 185×280 в логических px достижимо в
  GNOME/KDE/floating-режимах.
- X11: рамка убирается через override-redirect/`_MOTIF_WM_HINTS`, позиция
  задаётся свободно, drag — `_NET_WM_MOVERESIZE` или ручной пересчёт; паритет
  полный.

## 7. Шрифты, DPI и геометрия

Замены (fontconfig подставляет автоматически, но лучше задать явно):

| Windows | GNOME ≤47 | GNOME 48+ | KDE Plasma 6 | Примечание |
|---|---|---|---|---|
| Segoe UI | Cantarell | Adwaita Sans (вариант Inter) | Noto Sans | метрик-клона в системе нет |
| Consolas | DejaVu Sans Mono / Liberation Mono | то же | Noto Sans Mono | нет общедоступного метрик-клона |

- Adwaita Sans стал шрифтом GNOME 48 ([GNOME blog](https://blogs.gnome.org/monster/introducing-adwaita-fonts/)).
- Метрически совместимый с Segoe UI — Selawik (OFL), но он не установлен по
  умолчанию и не полностью повторяет кернинг
  ([Arch Wiki: metric-compatible fonts](https://wiki.archlinux.org/title/Metric-compatible_fonts)).
  Вариант — забандлить Selawik + моно-шрифт и явно указать семейства.
- Последствия для `SPEC.md` §2: координаты абсолютные, поэтому текст не
  «переедет», но может обрезаться. Риски: заголовок `pwdg 27.2.1` в боксе
  116×27 (10 pt bold) и строка пароля 165×21 (Consolas 10/14 bold). DejaVu Sans
  Mono шире Consolas примерно на 9 % (0.602 em против ~0.55 em), 64 символа не
  влезали и на Windows — важно сохранить то же поведение обрезки, а не получить
  перенос/скролл.
- DPI: на Wayland приложение живёт в логических координатах, масштаб применяет
  композитор (fractional scale — через `wp_fractional_scale_v1`); на X11
  «логичность» зависит от тулкита и `Xft.dpi`/`GDK_SCALE`. Абсолютная раскладка
  предполагает 96 DPI; при 150–200 % нужно проверить, что тулкит масштабирует
  всю сетку, а не только шрифт (иначе блоки 165 px «поедут» относительно текста).
  В `UI-NOTES.md` уже зафиксировано, что смена DPI после создания окна layout не
  пересчитывает — на Linux это станет заметнее.

## 8. XDG-пути, автозапуск, single-instance, детект среды

- **Настройки**: `$XDG_CONFIG_HOME/pwdg/settings.json` (по умолчанию
  `~/.config/pwdg/settings.json`) — [XDG Base Directory](https://specifications.freedesktop.org/basedir-spec/latest/).
  Сейчас `internal/config/config.go:48-57` жёстко читает `APPDATA` и возвращает
  ошибку, если её нет; на Linux `Load()` молча отдаст дефолты, а сохранение не
  произойдёт. Это правка `config.Dir()` (в зоне `linux-integration`), без неё
  «настройки сохраняются» не работает.
- **Автозапуск**: `~/.config/autostart/pwdg.desktop`, ключи `Type=Application`,
  `Exec=pwdg`, `Hidden=true` для отключения; GNOME дополнительно понимает
  `X-GNOME-Autostart-enabled` ([Autostart spec](https://specifications.freedesktop.org/autostart-spec/latest/)).
  «Старт в трее» — из `settings.json` (`StartMinimized`), отдельный флаг не нужен.
- **`.desktop` обязателен и для портала**: reverse-DNS id (например
  `io.github.ashtray01.pwdg.desktop`) — это portal identity и одновременно
  `app_id` окна (`xdg_toplevel.set_app_id`), от которого зависят иконка в
  панели, правила KWin и группировка окон.
- **Single-instance**: `flock()` на `$XDG_RUNTIME_DIR/pwdg.lock` (tmpfs, чистится
  при логауте) — [flock(2)](https://man7.org/linux/man-pages/man2/flock.2.html);
  альтернатива — D-Bus-имя `io.github.ashtray01.pwdg` и `org.freedesktop.Application`.
  Для CLI-режима нужен канал «попросить запущенный инстанс показать окно/скопировать».
- **Детект**: `XDG_SESSION_TYPE=wayland|x11`, `WAYLAND_DISPLAY`, `DISPLAY`,
  `XDG_CURRENT_DESKTOP` ([pam_systemd](https://www.freedesktop.org/software/systemd/man/latest/pam_systemd.html)).
  XWayland определяется как «сессия wayland, но тулкит выбрал X11-бэкенд»
  (`GDK_BACKEND=x11`); надёжного «я под XWayland» флага нет — только косвенно.

## 9. Матрица приёмки (дистрибутив × поведение)

О — обязательно и достижимо, Д — деградация (описать в релиз-ноутах),
Н — невозможно. Проверять вручную в VM (G3), если не указано иное.

| Среда | Хоткей | Трей | Copy без фокуса | TTL-очистка | Захват-исключение | Drag | Размер/позиция | Настройки/автозапуск |
|---|---|---|---|---|---|---|---|---|
| X11 + KDE/Xfce | О | О (XEmbed/SNI) | О | О | Н | О | О/О | О |
| X11 + GNOME | О | Н | О | О | Н | О | О/О | О |
| Ubuntu 24.04, GNOME 46 | Н | Д (extension включён) | Н | Н | Н | О | О/Н | О |
| Fedora 42, GNOME 48 | О (диалог) | Д (extension вручную) | Н | Н | Н | О | О/Н | О |
| KDE neon, Plasma 6.4 | О (молча) | О | О | О | Н | О | О/Д | О |
| KDE Plasma 6.6 | О | О | О | О | Д (правило окна) | О | О/Д | О |
| Debian 13, Plasma 6.3 | О | О | О | О | Н | О | О/Д | О |
| Arch + sway | Н (bindsym на `--copy`) | Д (waybar) | Д | Д | Н | Д (floating) | Д/Н | О |
| Arch + Hyprland | О | Д (waybar) | Д | Д | Н | Д (floating) | О/Н | О |

## 10. Что реально проверяется в headless-CI

| Инструмент | Что покрывает | Чего не покрывает |
|---|---|---|
| `Xvfb` | создание окна, геометрия, X11-клипборд и `XGrabKey` (регистрация/конфликт), отрисовка | WM-декорации, реальный фокус-менеджмент, DPI |
| `weston --backend=headless` | xdg-shell, CSD, рендер кадров, отсутствие порталов | ввод, портал GlobalShortcuts, трей, клипборд-фокус |
| `cage` (wlroots, kiosk) | запуск под wlroots, fullscreen-поверхность | несколько окон, тайлинг, панель |
| `sway` c `WLR_BACKENDS=headless` | xdg-shell + тайлинг, `swaymsg`-сценарии | синтетический ввод (нужен uinput/ydotool — в CI недоступно) |
| `kwin_wayland` test server | «Xvfb для Wayland» от KDE: seat, fake input | порталы, реальные настройки KDE |
| GNOME/Mutter headless | только smoke-тест запуска | портал и consent-диалог — нет |

Ссылки: [Xvfb(1)](https://www.x.org/releases/X11R7.7/doc/man/man1/Xvfb.1.xhtml),
[weston(1)](https://manpages.debian.org/unstable/weston/weston.1.en.html),
[cage](https://github.com/cage-kiosk/cage),
[WLR_BACKENDS](https://gitlab.freedesktop.org/wlroots/wlroots/-/blob/master/docs/env_vars.md),
[KWin test server](https://invent.kde.org/plasma/kwin/-/commit/682652714d920db589eca1b5c560a20091658f77).

Только руками в VM: consent-диалог GNOME 48, видимость трея на стоковом GNOME,
исключение из захвата (KDE 6.6), позиционирование окна, реальные шрифты и DPI при
150/200 %, поведение клипборда при потере фокуса.

## 11. Идея `pwdg --copy` + бинд средствами DE

Сейчас в `internal/cli/cli.go` флага `--copy` нет вообще; `main.go` отправляет
любые аргументы в `cli.Run`, который вернёт exit 2 «flag provided but not
defined». Чтобы идея работала, нужно:

1. `--copy` (сгенерировать по настройкам и положить в клипборд, ничего не
   печатать), `--quiet` и, желательно, `--preset`/`--settings` для сценариев
   «другой профиль на бинд».
2. Не завершаться сразу: на X11 selection умирает вместе с процессом, на Wayland
   data source умирает с клиентом. Либо форк-хранитель (как `wl-copy`), либо —
   лучше — IPC к уже запущенному инстансу (`flock`/D-Bus из §8), который владеет
   клипбордом и TTL.
3. Тогда `--copy` бесплатно получает автоочистку и «не плодить процессы».

Бинды: sway `bindsym $mod+p exec pwdg --copy`; Hyprland
`bind = SUPER, P, exec, pwdg --copy`; KDE System Settings → Shortcuts → Custom;
GNOME Settings → Keyboard → Custom Shortcuts.

Насколько снимает проблему: хоткей — почти полностью (работает на GNOME 46/47,
sway, любом DE, не зависит от портала). Клипборд — нет: процесс, запущенный
шорткатом, на GNOME всё равно без фокуса, и запись отклонит mutter; лечится только
XWayland-режимом (§3.3) или показом окна перед копированием. Трей и
захват-исключение не решаются вовсе. Вывод: это обязательный **фолбэк** и
документированный сценарий, но не замена встроенному пути.

## 12. Три самые опасные потери паритета

1. **Copy из фона на GNOME Wayland** — ломает главный сценарий «хоткей/трей →
   пароль уже в буфере» и автоочистку TTL. Это не «фича недоступна», а тихая
   потеря security-свойства: пароль может остаться в буфере навсегда.
2. **Глобальный хоткей на GNOME 46/47 и sway** — без него продукт теряет смысл
   «быстрее, чем открыть менеджер паролей»; `--copy` требует ручной настройки,
   то есть «как на Windows» не получается.
3. **Исключение из захвата экрана** — обещание README на Linux не выполнимо;
   максимум — KDE 6.6 с ручным правилом. Нужно либо менять формулировку
   (честно писать «Windows-only»), либо принять как известное ограничение.

Почти столь же опасно: **трей на стоковом GNOME** (пользователь не видит
приложения после Esc) — это не потеря функции, а потеря обнаружимости.

## 13. Вопросы к двери G1

1. Контракт паритета: считаем ли хоткей и copy-из-фона **обязательными** на
   GNOME 48+/KDE, а на GNOME 46/47/sway — документированной деградацией с
   `--copy`? Или GNOME 46/47/sway вообще вне матрицы?
2. Разрешаем ли ставить `.desktop` с reverse-DNS id и тем самым требовать
   «установленное» приложение (портал и трей без этого не работают)? AppImage
   без установки `.desktop` ухудшает и хоткей, и иконку.
3. Допустим ли XWayland-режим (`GDK_BACKEND=x11`) как штатный фолбэк для
   клипборда на GNOME, или это «нечестный Wayland»? Это прямо влияет на выбор
   тулкита в ADR-001.
4. Согласны ли на бандл шрифтов (Selawik + моно) ради геометрии, или принимаем
   системные шрифты и возможные обрезки текста?
5. Формулировка README про «окно исключено из захвата»: меняем на
   «Windows; KDE 6.6 — вручную» или считаем регрессией?
6. `pwdg --copy`: делаем IPC к запущенному инстансу (сложнее, но TTL и
   single-instance бесплатно) или автономный форк-хранитель (проще, но два
   владельца клипборда)?
7. Flatpak: если когда-нибудь — песочница ломает хоткей/трей/клипборд сильнее,
   чем AppImage/.deb; подтверждаем решение D4 «не сейчас»?
