# ADR-001. UI-тулкит для Linux-порта pwdg

| Поле | Значение |
|---|---|
| Статус | Proposed, ждёт двери **G1** |
| Дата | 2026-12-06 |
| Автор | `toolkit-adr` |
| Вход | `docs/plan/LINUX-PORT.md`, `docs/SPEC.md`, `docs/UI-NOTES.md`, `internal/ui/*`, `docs/design/PLATFORM-SEAM.md` |
| Решение | **gotk4 / GTK4** для окна и отрисовки + точечные pure-Go компоненты (`jezek/xgb`, `godbus`) для X11-хоткея, portal-хоткея и трея |
| Не меняется | Windows-сборка на `walk` (до отдельного решения), `internal/core`, `config`, `theme` |

## 1. Контекст и силы

`pwdg` — окно 185×280 со своей рамкой, заголовком, абсолютной геометрией
(`SPEC §2`), 10 палитрами, попапом тем, диалогами, треем, хоткеем и буфером с TTL.
Windows-реализация — `walk` (последний коммит 2021, заморожен), `CGO_ENABLED=0`;
нужен Linux-паритет **поведения**, не пикселей. Рамку решения задают три силы:

1. **Среда.** WSL, Docker, gcc/clang/zig на хосте нет: любой cgo-тулкит собирается
   только в GitHub Actions (`LINUX-PORT §2`), цикл = push + прогон CI.
2. **Frameless + drag + попап — входной билет.** На Wayland приложение не двигает
   и не позиционирует toplevel само: только `xdg_toplevel.move` и `xdg_popup`
   средствами тулкита. Публичного API для этого у Fyne нет (см. §3а).
3. **Офлайн-инструмент для секретов.** Каждый мегабайт рантайма и каждый движок
   в процессе — поверхность атаки и удар по обещанию README.

## 2. Критерии и веса
Шкала 1–5 (5 — лучше). Веса — приоритеты продукта, не вкусовщина.

| # | Критерий | Вес | Почему такой вес |
|---|---|---|---|
| 1 | Безрамочное окно + drag | 14 | Идентичность продукта; без этого паритета нет |
| 2 | Кастомная отрисовка: темы, кнопки, попап | 12 | 10 палитр, попап-превью, вспышка `Success` |
| 3 | Слайдер / поля / диалоги | 6 | Есть готовые виджеты у всех, кроме (г) |
| 4 | Трей | 8 | Паритет-фича, на Linux всегда через DBus |
| 5 | Глобальный хоткей | 8 | Главная «скорость» продукта; на Wayland — только portal |
| 6 | Клипборд с TTL | 6 | Автоочистка «если всё ещё наш» |
| 7 | Wayland | 10 | В 2026 это дефолт сессии, а не опция |
| 8 | Размер AppImage | 6 | Обещание «один файл, без установки» |
| 9 | cgo / системные зависимости | 6 | Ubuntu 22.04+, Debian 12+, Fedora 36+ |
| 10 | Скорость локального цикла | 5 | Локальной сборки нет; цена ошибки — прогон CI |
| 11 | Зрелость / риск заброшенности / лицензия | 7 | `walk` уже показал, чем это кончается; MIT-продукт |
| 12 | Доверие: нет сети, нет JS/сетевого стека | 6 | Продукт про секреты |
| 13 | Трудозатраты | 6 | Один разработчик + агенты |

## 3. Варианты

### (а) Fyne 2.8
Активный тулкит (2.8 — июль 2026), Wayland выбирается автоматически с 2.8, cgo +
OpenGL (`gcc`, `libgl1-mesa-dev`, `xorg-dev`), трей через `fyne.io/systray`
(DBus SNI). **Блокер:** публичного frameless-API нет — в `fyne.Window` только
`SetFullScreen`; frameless делают хаком через внутренний GLFW-хинт
(`GLFW_DECORATED`), например обёртка `glance`. Перетаскивания
(`xdg_toplevel.move`) нет вовсе: на Wayland окно будет с рамкой или неподвижным.

### (б) gotk4 / GTK4
Go-биндинги GTK4 (v0.4.1, август 2026, MPL-2.0, `gdk/v4` импортируют ~67 модулей).
GTK4 — зрелый C-тулкит (LGPL-2.1+), нативный Wayland и X11, `GtkFixed` для
абсолютной геометрии, `gtk_window_set_decorated(false)` + `gdk_toplevel_begin_move`
для frameless-drag, `GtkPopover` (xdg_popup) для попапа тем, CSS-провайдер для
палитр, `GdkClipboard.IsLocal()` для «очистить, только если всё ещё наш».
Трея в GTK4 нет — SNI на `godbus/dbus` (pure Go); хоткея нет — X11 `XGrabKey`
через `jezek/xgb` + `org.freedesktop.portal.GlobalShortcuts` на Wayland.

### (в) Wails v3
v3.0.0 — стабильный (2026), MIT. UI — HTML/CSS/JS в WebKitGTK; frameless и drag —
first-class (`Frameless`, CSS `--wails-draggable`), есть `SystemTray`, API
хоткеев (Wayland — portal), клипборд. Linux: GTK4 + **WebKitGTK 6.0** по
умолчанию, GTK3 + WebKit2GTK 4.1 — legacy до v3.1. UI крутится в браузере
локально, интеграция — только в CI.

### (г) Свой тонкий клиент на X11 + Wayland, чистый Go
`jezek/xgb` + `neurlang/wayland`, SHM-буферы, свои виджеты, текст через
`go-text/typesetting`. Плюсы: без cgo, локальная кросс-компиляция, AppImage
6–10 МБ. Минусы: писать тулкит (текст, ввод, IME, слайдер, клипборд, трей,
хоткей, два бэкенда) — 14–18 недель и постоянный риск регрессий.

## 4. Сравнение по критериям

| Критерий | (а) Fyne 2.8 | (б) gotk4/GTK4 | (в) Wails v3 | (г) свой клиент |
|---|---|---|---|---|
| Безрамочное окно | ⚠️ нет API, хак через GLFW | ✅ `set_decorated(false)` | ✅ `Frameless: true` | ✅ нет декораций (на KDE/wlroots нужен `xdg-decoration`) |
| Drag за заголовок | ❌ нет `begin_move` | ✅ `gdk_toplevel_begin_move` | ✅ CSS-зона → GTK move | ⚠️ `xdg_toplevel.move(seat,serial)` вручную |
| Кастомная отрисовка, темы | ✅ canvas/custom widget | ✅ DrawingArea + cairo + CSS | ✅ HTML/CSS | ✅ всё вручную |
| Попап тем | ✅ overlay внутри окна | ✅ `GtkPopover` = xdg_popup | ⚠️ только overlay (второе окно на Wayland не спозиционировать) | ⚠️ xdg_popup вручную |
| Слайдер/поля/диалоги | ✅ | ✅ GtkScale/GtkEntry/GtkWindow | ✅ HTML (+ native window) | ❌ 2–3 недели |
| Трей | ✅ systray (DBus SNI) | ⚠️ нет в GTK4, свой SNI (~1 нед.) | ✅ API | ⚠️ SNI вручную |
| Глобальный хоткей | ❌ | ⚠️ нет API (xgb + portal) | ✅ API, Wayland — portal | ⚠️ вручную |
| Клипборд + TTL | ✅ | ✅ `GdkClipboard.IsLocal()` | ✅ | ⚠️ `wl_data_device`/X11 selection |
| Wayland | ⚠️ дефолт, но frameless/drag не решены | ✅ нативный | ✅ но WebKit DMABUF/NVIDIA-нюансы | ⚠️ два бэкенда |
| Исключение из захвата | ❌ | ❌ | ❌ | ❌ (аналога `WDA_EXCLUDEFROMCAPTURE` нет) |

| Инженерия | (а) Fyne | (б) GTK4 | (в) Wails | (г) свой |
|---|---|---|---|---|
| AppImage, оценка | 20–35 МБ | 12–16 МБ thin / 40–55 МБ c GTK4 | 15–25 МБ + WebKitGTK на хосте / 180–250 МБ с WebKit | 6–10 МБ |
| cgo и зависимости | cgo, GL, X11-dev | cgo, `libgtk-4-dev` (runtime `libgtk-4-1`) | cgo, GTK4 + WebKitGTK 6.0 | нет cgo |
| Сборка в CI (первый прогон) | 6–9 мин | 5–8 мин | 8–12 мин (+npm) | 1,5–2,5 мин |
| Локальный цикл | нет сборки, только CI | нет сборки, только CI | UI в браузере, интеграция в CI | `GOOS=linux` локально; запуск в CI |
| Зрелость/риск | активен, но frameless вне контракта | GTK4 зрелый, биндинги — один мейнтейнер | v3 стабилен с 2026, молодой API | наш код, наш риск |
| Лицензия | BSD-3-Clause | GTK LGPL-2.1+, gotk4 MPL-2.0 | MIT | BSD/MIT (xgb, dbus) |
| Недели | 6–8, но с блокером | **8,5 (7–10)** | 5–6 | 14–18 |

## 5. Скоринг
Оценка (вклад = вес × оценка).

| Критерий (вес) | Fyne | GTK4 | Wails | Свой |
|---|---|---|---|---|
| Frameless + drag (14) | 2 (28) | 5 (70) | 5 (70) | 5 (70) |
| Отрисовка/темы/попап (12) | 5 (60) | 4 (48) | 5 (60) | 3 (36) |
| Виджеты/диалоги (6) | 4 (24) | 5 (30) | 5 (30) | 1 (6) |
| Трей (8) | 4 (32) | 2 (16) | 5 (40) | 2 (16) |
| Хоткей (8) | 1 (8) | 3 (24) | 4 (32) | 3 (24) |
| Клипборд TTL (6) | 4 (24) | 4 (24) | 4 (24) | 4 (24) |
| Wayland (10) | 3 (30) | 5 (50) | 4 (40) | 4 (40) |
| Размер AppImage (6) | 2 (12) | 4 (24) | 2 (12) | 5 (30) |
| cgo/зависимости (6) | 2 (12) | 4 (24) | 2 (12) | 5 (30) |
| Локальный цикл (5) | 2 (10) | 2 (10) | 5 (25) | 4 (20) |
| Зрелость/лицензия (7) | 5 (35) | 5 (35) | 3 (21) | 2 (14) |
| Доверие/нет JS (6) | 4 (24) | 5 (30) | 2 (12) | 5 (30) |
| Трудозатраты (6) | 3 (18) | 4 (24) | 5 (30) | 1 (6) |
| **Итого** | **317 (63)** | **409 (82)** | **408 (82)** | **346 (69)** |

GTK4 и Wails идут вплотную (409 против 408). Решают не баллы, а два необратимых
свойства: обязательный WebKitGTK 6.0 (сужение дистрибутивов, утяжеление
артефакта) и JS/сетевой стек внутри инструмента, который обещает «нет сети».
Поэтому выбираем GTK4, а Wails держим как план отката.

## 6. Решение
**Берём gotk4/GTK4 (вариант б).** Обоснование:

1. **Единственный cgo-вариант, где frameless-drag и попап — штатные механизмы
   GTK4/Wayland** (`set_decorated(false)`, `gdk_toplevel_begin_move`,
   `GtkPopover`→xdg_popup), а не хак и не второе окно. Критерии 1, 2 и 7
   (вес 36) закрыты без оговорок.
2. **GtkFixed даёт 1:1 перенос таблицы `SPEC §2`** — без «примерно как в CSS».
3. **Трей и хоткей — единственные недостающие куски, и оба закрываются pure-Go
   кодом** (`godbus` SNI, `xgb` XGrabKey, portal) за ~2 недели; они не зависят
   от тулкита и переживут его замену.
4. **Артефакт и доверие.** 12–55 МБ против 180–250 МБ у Wails при бандлинге
   WebKit; нет JS-движка и сетевого стека WebKit в процессе с секретами.
5. **Лицензии и риск** совместимы: GTK — LGPL-2.1+ (динамическая линковка),
   gotk4 — MPL-2.0; GTK4 ABI-стабилен 25 лет, gotk4 пиннится в `go.mod`, и при
   его смерти остаётся прямой cgo-путь. Это ниже риска «ещё одного walk».

Цена решения — **+3 недели против Wails** и худший локальный цикл.

## 7. Что мы теряем (явно)
1. **`WDA_EXCLUDEFROMCAPTURE`** — аналога на Linux нет: окно попадёт в скриншоты
   и запись экрана. Обещание README становится Windows-only.
2. **«Один exe без установки»** → «один AppImage или .deb»; формулировка про exe
   остаётся только для Windows.
3. **Хоткей на Wayland** — через portal: комбинацию подтверждает пользователь,
   она может быть переназначена; на GNOME < 48 и без `xdg-desktop-portal` хоткея
   нет (деградация + `pwdg --copy` для бинда средствами DE). Активация окна из
   фона возможна только с activation-token, иначе окно поднимется без фокуса.
4. **Трей на ванильном GNOME** не появится без расширения AppIndicator; на
   KDE/XFCE/Cinnamon/waybar работает.
5. **Позиция 200,200** и позиционирование попапа рядом с окном на Wayland не
   гарантируются (решает композитор); попап тем переезжает в `GtkPopover`,
   привязанный к кнопке «+», — поведение то же, координаты другие.
6. **Шрифты**: Segoe UI/Consolas нет — DejaVu Sans/Mono (или Liberation), метрики
   заголовка и пароля будут другими.
7. **Settings/Fun** станут GTK4-окнами с client-side decorations; размеры
   340×414 и 440×260 и поведение сохраняем.
8. **Два UI-кода**: Windows на `walk`, Linux на GTK4; общие только `core`,
   `config`, `theme`, `platform`; локальная сборка Linux по-прежнему невозможна.
9. **Зависимость `libgtk-4-1` (>= 4.6)** в `.deb`; в AppImage GTK4 можно вложить,
   но это +30–40 МБ и обязательства LGPL (тексты лицензий, замена библиотек).

## 8. Следствия для кода и шва

- **Правка шва до G2.** Linux-реализация `platform.Window` и `platform.Clipboard`
  не может быть cgo-free, если окно рисует GTK: предлагается
  `internal/platform/linuxgtk/` (`//go:build linux && cgo`) с `Window`,
  `Clipboard`, `Foreground/MoveTo`, а `platform/linux` остаётся без cgo для
  `Hotkey` (xgb/portal), `Tray` (godbus), `Paths`, `ScreenSize`. Контракты
  К1–К10 не меняются.
- `internal/ui` — walk-пакет под `//go:build windows`; `internal/ui/gtk` — под
  `//go:build linux && cgo`. Логика (генерация, кулдауны 10 с/3 с, TTL, константы
  геометрии, темы) выносится в toolkit-независимый пакет, чтобы не дублировать
  поведение.
- Геометрия — `GtkFixed` + `SetSizeRequest` из тех же констант `SPEC §2`
  (185×280, заголовок 27, ✖ 159,1,26,25, тело 10,37,165,233); DPI — на GTK4.
- Трей-иконка создаётся **до** окна (инвариант `UI-NOTES`); при ошибке SNI окно
  живёт, `Esc` — единственный вход в «скрыть в трей».
- Спайк — отдельный модуль `spike/gtk4/go.mod`, чтобы `go.mod` корня и
  Windows-сборка `CGO_ENABLED=0` остались нетронутыми.

## 9. Упаковка и README

| Артефакт | Содержимое | Размер (оценка) | Зависимости |
|---|---|---|---|
| `.deb` | ELF + `.desktop` + PNG-иконки | 6–9 МБ | `libgtk-4-1 (>= 4.6)`, `libc6`, `fonts-dejavu-core` |
| AppImage thin | ELF + иконки | 12–16 МБ | GTK4 на хосте |
| AppImage bundled | ELF + GTK4 + Adwaita + loaders | 40–55 МБ | glibc >= 2.35; FUSE или `--appimage-extract-and-run` |

- **glibc-база:** контейнер `ubuntu:22.04` (glibc 2.35, GTK 4.6), не
  `ubuntu-latest` (24.04), иначе AppImage не стартует на Debian 12.
- **GTK-база:** 4.6 покрывает Ubuntu 22.04+, Debian 12+, Fedora 36+; API новее
  4.6 (например, `GtkWindowHandle` из 4.18) не используем.
- **README** (предложение): «Windows — один `pwdg.exe` без установки. Linux —
  `pwdg-<v>-linux-x86_64.AppImage` (один файл; GTK4 внутри либо в системе) или
  `.deb`. Сети нет ни в одной сборке.» Строку про исключение из захвата —
  пометить Windows-only. **Flatpak** не рассматриваем (песочница ломает
  хоткей/трей/клипборд), см. D4.

## 10. Спайк G2
**Цель:** одним прогоном CI (≤ 12 мин) доказать, что GTK4 доводится до рабочего
окна и что самые рискованные механизмы живут вместе. **Бюджет:** 4 дня, ≤ 6
прогонов. Код — `spike/gtk4/` (отдельный модуль, корневой `go.mod` не трогаем).

Состав:

1. `GtkApplication` + `GtkWindow` 185×280, `set_decorated(false)`,
   `set_resizable(false)`, `GtkFixed` с константами `SPEC §2`.
2. Заголовок 185×27 `#333333`: `GtkDrawingArea` + cairo, текст, ✖-хитбокс
   159,1,26,25; `GtkGestureDrag` → `gdk_toplevel_begin_move`.
3. Одна тема (Dark): CSS-провайдер + нарисованные Generate/Copy и чекбокс;
   `GtkScale` 8…64 с меткой `Length: N`.
4. Хоткей: X11 `XGrabKey(Ctrl+Alt+P)` через `xgb` → `generate + copy + present`;
   на Wayland — попытка `GlobalShortcuts`, иначе `SKIP: portal unavailable`.
5. Клипборд: `GdkClipboard.SetText`, TTL 5 с, очистка только при `IsLocal()`,
   вспышка 0,9 с; `xclip -o` до/после TTL.
6. Две сессии: X11 (`Xvfb` + `openbox`) и Wayland (`sway`/`weston headless`).

Артефакт `spike-<sha>`:

- `pwdg-spike-linux-amd64` (ELF) + `pwdg-spike.AppImage` (type 2) + `ldd.txt`;
- `screenshots/{x11,wayland}-dark.png` (пиксель (5,5) == `#333333`) и
  `geometry.txt` (`xdotool getwindowgeometry`, позиция ✖);
- `logs/{x11,wayland}-run.log`, `logs/portal-probe.txt`;
- `spike-report.md` — PASS/FAIL по 6 пунктам + URL прогона.

Приёмка: X11 — все 6 пунктов (включая «окно сдвинулось после синтетического
drag»); Wayland — пункты 1–3 и 5, хоткей работает или честно `SKIP`. Два и более
провала → откат (§12).

## 11. Оценка трудозатрат

| Подсистема (GTK4) | Недели |
|---|---|
| Шов, build-теги, `platform/linuxgtk`, каркас CI | 0,5 |
| Окно, заголовок, drag, `GtkFixed`, геометрия, DPI | 1,5 |
| Темы + набор кастомных виджетов (кнопки, чекбоксы, пароль, вспышка) | 1,5 |
| Попап тем (`GtkPopover`, 10 превью) | 0,5 |
| Диалоги Settings/Fun, энтропия, валидация, сохранение | 1,0 |
| Трей SNI (`godbus`, меню, TaskbarCreated-аналог не нужен) | 1,0 |
| Хоткей X11 (`xgb`) + Wayland (portal) + деградация | 1,0 |
| Клипборд/TTL, Ctrl+G/Ctrl+C/Esc, средняя кнопка, hover-троттлинг | 0,5 |
| Упаковка AppImage/.deb, релизный CI, glibc-база | 1,0 |
| QA-матрица (2 дистрибутива × 2 сессии) и фиксы | 1,0 |
| **Итого последовательно** | **9,5** |
| **P50 с параллельным треем/хоткеем** | **8,5 (диапазон 7–10)** |

Для сравнения: Wails v3 — 5–6 недель; свой клиент — 14–18; Fyne — 6–8, но блокер
frameless/drag не закрыт, то есть срок недостижим.

## 12. Риски, триггеры, откат

| Риск | Вероятность | Триггер к откату |
|---|---|---|
| gotk4 не собирается/дырявый API (`BeginMove`, `Popover`, clipboard) | средняя | > 1 прогона CI на «просто собрать» или патч биндингов > 150 строк |
| Frameless/drag или хоткей+клипборд не решаются на Wayland | средняя | пункт 2 спайка FAIL или оба `SKIP` в одном прогоне |
| GTK4 нет на 2 из 3 целевых дистрибутивов | низкая | проверка `apt-cache policy libgtk-4-1` в CI |
| AppImage > 60 МБ или не стартует на Debian 12 | средняя | пункт упаковки спайка FAIL |
| Ещё один замороженный тулкит (судьба walk) | низкая | нет коммитов gotk4 > 9 месяцев |

**План отката (Wails v3): 1 неделя решения + 5–6 недель порта.**

1. Стоп-решение принимает lead по отчёту спайка, не позже 5-го дня.
2. `platform` и контракты К1–К10 сохраняются, `core/config/theme` не трогаются;
   выкидываются `ui/gtk` и спайк (≈1,5 недели sunk cost).
3. Wails-порт: `Frameless` + CSS-drag, HTML/CSS вместо `GtkFixed`, `SystemTray`,
   хоткей через portal, клипборд-API; те же AppImage/.deb, но зависимость
   `libwebkitgtk-6.0-4` и новый список дистрибутивов (Ubuntu 24.04+, Debian 13+;
   на 22.04 — legacy `-tags gtk3`, снимается в v3.1).
4. Цена отката: AppImage без WebKit требует системный WebKit, bundled-вариант
   180–250 МБ; «один файл» ухудшается сильнее. Фиксируем это в G1 заранее.
5. Второй эшелон (если и Wails не подходит): X11-only клиент на `xgb` с честным
   «Wayland не поддерживается» — хуже паритета, но дешевле двух бэкендов.

## 13. Вопросы к G1
1. **База дистрибутивов:** Ubuntu 22.04+/Debian 12+/Fedora 40+ и GTK >= 4.6 — или режем 22.04 и берём 4.10+?
2. **AppImage:** thin (12–16 МБ, GTK4 с хоста) или bundled (40–55 МБ, GTK4 внутри)? Рекомендация — bundled.
3. **Хоткей на Wayland:** принимаем portal-поведение (подтверждение/смена комбинации) и отсутствие хоткея на GNOME < 48?
4. **Трей на GNOME:** принимаем «нет иконки без расширения AppIndicator»? Добавляем `Recommends:` в `.deb`?
5. **README:** согласуем новую формулировку про один файл и Windows-only исключение из захвата?
6. **Шов:** разрешаем `platform/linuxgtk` (cgo) для `Window`/`Clipboard` и правку §4 `PLATFORM-SEAM`? Иначе +1 неделя на чистый Wayland/X11.
7. **Windows-UI:** `walk` остаётся замороженным до отдельного решения или позже унифицируем на GTK4?
8. **Спайк:** подтверждаем бюджет 4 дня / 6 прогонов и право lead'а переключиться на Wails по отчёту?

## 14. Ссылки

- Fyne: [v2.8](https://fyne.io/blog/2026/07/13/fyne-v2.8-released/), [Window API](https://docs.fyne.io/api/v2/fyne/window/), [tray](https://docs.fyne.io/explore/systray/), [fyne.io/systray (SNI)](https://socket.dev/go/package/fyne.io/systray)
- GTK4: [`set_decorated`](https://docs.gtk.org/gtk4/method.Window.set_decorated.html), [`GtkFixed`](https://docs.gtk.org/gtk4/class.Fixed.html), [`GtkPopover`](https://docs.gtk.org/gtk4/class.Popover.html), [`GdkClipboard`](https://docs.gtk.org/gdk4/class.Clipboard.html), [`Toplevel.begin_move`](https://docs.gtk.org/gdk4/method.Toplevel.begin_move.html)
- gotk4: [pkg.go.dev](https://pkg.go.dev/github.com/diamondburned/gotk4), [gdk/v4](https://pkg.go.dev/github.com/diamondburned/gotk4/pkg/gdk/v4)
- Wails: [status](https://v3.wails.io/status/), [Linux packaging](https://v3.wails.io/guides/build/linux/), [frameless + CSS drag](https://wails.io/features/windows/frameless/), [global shortcuts](https://v3.wails.io/features/keyboard/global-shortcuts/)
- Wayland: [xdg-decoration](https://wayland.app/protocols/xdg-decoration-unstable-v1), [GlobalShortcuts portal](https://flatpak.github.io/xdg-desktop-portal/docs/doc-org.freedesktop.portal.GlobalShortcuts.html), [GNOME 48 portal](https://gitlab.gnome.org/Teams/Websites/release.gnome.org/-/merge_requests/52)
- Свой клиент: [jezek/xgb](https://pkg.go.dev/github.com/jezek/xgb), [neurlang/wayland](https://pkg.go.dev/github.com/neurlang/wayland), [mutter: SSD под Wayland не будет](https://gitlab.gnome.org/GNOME/mutter/-/work_items?state=closed)
