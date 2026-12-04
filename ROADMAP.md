# pwdg — аудит, видение и дорожная карта

- **Дата аудита:** 2026-11-18
- **Ревизия:** `main` @ `8fefe23` на момент аудита; состояние после чистки и релиза 5.12 — см. ниже
- **Релизы:** `5.10`, `5.11` · **Лицензия:** MIT · **Стек:** Python 3.10+/Tkinter/PyInstaller
- **Аудитория:** владелец репозитория, будущие контрибьюторы

Документ фиксирует текущее состояние проекта, все найденные недостатки и преимущества,
а затем задаёт **видение продукта и план будущих коммитов** — от срочных исправлений
до перехода на модульную архитектуру, CLI и веб-версию.

---

## Содержание

0. [TL;DR](#0-tldr)
1. [Снимок текущего состояния](#1-снимок-текущего-состояния)
2. [Что уже хорошо](#2-что-уже-хорошо)
3. [Аудит недостатков](#3-аудит-недостатков)
4. [Приоритеты](#4-приоритеты)
5. [Видение](#5-видение)
6. [Дорожная карта коммитов](#6-дорожная-карта-коммитов)
7. [Целевая архитектура](#7-целевая-архитектура)
8. [QA и релизный процесс](#8-qa-и-релизный-процесс)
9. [GitHub-настройки и документация](#9-github-настройки-и-документация)
10. [KPI](#10-kpi)
11. [Риски и анти-цели](#11-риски-и-анти-цели)
12. [Стандарты и источники](#12-стандарты-и-источники)

---

## 0. TL;DR

1. **Продуктовое ядро хорошее**: приложение офлайн, без зависимостей и телеметрии,
   быстро копирует пароль, даёт 10 тем и гарантирует по одному символу из каждого выбранного класса.
   Это правильная основа для отдельного генератора.
2. **Главный технический дефект** — модуль `random` (Mersenne Twister) вместо `secrets`.
   Для инструмента, который создаёт секреты, это недопустимо: генератор обязан использовать CSPRNG
   ([`./pwdg5.11.py#L3`](./pwdg5.11.py#L3), [`#L339-L343`](./pwdg5.11.py#L339)).
3. **Главный репутационный дефект** — пранк-экран «Вы захвачены вирусом» с TON-кошельком в релизе 5.11
   ([`open_settings`](./pwdg5.11.py#L138)). Он попал в опубликованный exe, усиливает ложные срабатывания
   антивирусов и разрушает доверие к security-инструменту. В релизных сборках его быть не должно.
4. **Нет гигиены секретов в UI**: пароль остаётся на экране, буфер обмена не очищается, нет скрытия/показа,
   окно не исключается из захвата экрана.
5. **Инженерная база отсутствует**: нет тестов, CI, линтеров, типов, `pyproject.toml`,
   версии в коде; 5.10 и 5.11 — почти полные дубликаты (99 % строк файла 5.10 повторяются в 5.11).
6. **GitHub-проект не оформлен**: README — 4 строки (189 байт), нет topics, homepage, CHANGELOG,
   SECURITY, CONTRIBUTING, шаблонов issue/PR, Actions; релизы — zip без контрольных сумм;
   в комментарии к issue #1 битая ссылка на `pwdg5.11.zip` (404).
7. **Рынок 2026 требует большего, чем «случайная строка 12 символов»**: passphrase-режим (Diceware/EFF),
   индикатор энтропии, пресеты политик, автоочистка буфера, QR для переноса на телефон,
   CLI и веб-версия без установки. NIST SP 800-63B-4 (июль 2025) сместил ориентир на длину ≥ 15
   символов для однофакторных паролей, запрет правил состава и проверку по спискам
   скомпрометированных паролей.
8. **План**: `v5.12.0` — доверие и гигиена (2 недели), `v6.0.0` — модульное ядро + passphrase + энтропия
   + CLI (4–6 недель), `v6.1.0` — «профи»-функции и подпись (4–6 недель), `v7.0.0` — PWA/кроссплатформа.
   Ниже — ~55 атомарных коммитов с готовыми сообщениями в Conventional Commits.
9. **Сводная оценка зрелости: 3.1 / 10.** Это не приговор: большая часть баллов возвращается
   за 2–3 недели работы (см. раздел 4).

---

## 1. Снимок текущего состояния

### 1.1 Код

| Метрика | Значение |
|---|---|
| Отслеживаемых файлов | 15 (Python, Batchfile, бинарные ассеты) |
| `pwdg5.11.py` | 412 строк, 23 функции/метода, 1 класс, 10 тем, 15 комментариев |
| `pwdg5.10.py` | 342 строки; отличается от 5.11 на +74/−4 строки, т.е. ~99 % строк файла 5.10 дословно повторяются в 5.11 |
| Дубликаты ассетов | `icon.ico` и `icon/icon.ico` — один и тот же blob (`1ce226a…`, 45 806 Б) |
| Внешние зависимости | нет (только stdlib) |
| Тесты / CI / линтеры / типы | отсутствуют |
| Версия в коде | отсутствует (`__version__` нет, версия только в заголовке окна) |
| Сборка | `pwdg.spec` + два `.bat`; PyInstaller `--onefile`, `upx=True`, без version-resource |
| Публикуемые артефакты | `pwdg5.10.zip` (8 241 961 Б), `pwdg5.11.winx64.zip` (8 268 908 Б) |

Совпадает с опубликованными релизами побайтно: SHA-256 локальных архивов равен `digest`
релизных ассетов (`1C9BB25B…`, `2A7B758F…`) — это плюс к воспроизводимости.

### 1.2 GitHub

| Параметр | Значение | Комментарий |
|---|---|---|
| Описание | `password generator` | слишком общее, без ключевых слов |
| Topics | нет | потеря бесплатного трафика из поиска GitHub |
| Homepage | нет | некуда вести пользователя |
| Wiki / Discussions / Projects | вкл. / выкл. / вкл. | wiki включена, но страниц нет; discussions выключены |
| Звёзды / форки / watchers | 1 / 0 / 0 | проект фактически не виден |
| Issues | 1 закрытый, 0 открытых | issue #1 «Add more viruses» (закрыт 2025-11-02) |
| Релизы | 2 (`5.11` — 14 скачиваний, `5.10` — 5) | теги без префикса `v` |
| CI/CD | нет | сборка и zip — вручную |
| Размер репозитория | ≈9,2 МиБ | в истории лежат GIF/PNG/MP4-записи |
| README | 189 байт | заголовок, 2 строки, 1 ссылка, 1 GIF |
| Коммиты | 21 | много «Add files via upload», «Update README.md» |

---

## 2. Что уже хорошо

- **Офлайн по умолчанию.** Нет сети, аккаунтов, телеметрии и облака — для генератора паролей это
  главное конкурентное преимущество перед веб-сервисами и «AI-генераторами».
- **Портативность.** Один `.exe` без установки и зависимостей; запускается на любой Windows x64.
- **Гарантия классов символов.** Пароль всегда содержит хотя бы по одному символу из каждого
  включённого набора, затем добивается из общего пула — это ожидаемое поведение для сайтов
  с «глупыми» политиками паролей.
- **Фильтр неоднозначных символов** `Il0oO` — снижает ошибки при ручном вводе.
- **Настраиваемый набор спецсимволов** — редкость даже в коммерческих генераторах.
- **10 тем**, включая Cyber/Terminal — приятная кастомизация для маленькой утилиты.
- **Быстрый сценарий**: Generate → Copy → визуальный отклик. Одна кнопка, без модальных окон.
- **Малый и читаемый код** (412 строк) — легко переписать в модульную архитектуру без «легаси-боли».
- **MIT-лицензия** — позволяет форки, встраивание и коммерческое использование.
- **Двуязычная аудитория** (RU/EN) при крошечном размере проекта.
- **Собранные артефакты воспроизводимы** и совпадают с релизами (проверено по SHA-256).

---

## 3. Аудит недостатков

Легенда: 🔴 критично · 🟠 важно · 🟡 желательно · ⚪ косметика.

### 3.1 Безопасность

| ID | Проблема | Где | Почему плохо | Приоритет |
|---|---|---|---|---|
| S1 | Используется `random`, а не `secrets` | [`#L3`](./pwdg5.11.py#L3), [`#L339-L343`](./pwdg5.11.py#L339) | MT19937 — не криптостойкий ГПСЧ; состояние предсказуемо по выходу. Для паролей это класс vulnerability, а не стилистика. | 🔴 |
| S2 | Буфер обмена не очищается | [`copy_password`](./pwdg5.11.py#L354) | Скопированный пароль остаётся в clipboard навсегда: его прочитают менеджеры буфера, RDP, синхронизация, вредоносное ПО. | 🔴 |
| S3 | Пароль не скрывается | [`#L292-L300`](./pwdg5.11.py#L292) | Пароль постоянно виден на экране; демонстрации экрана, скриншоты, записи (в репозитории лежат записи экрана!) раскрывают секрет. | 🟠 |
| S4 | Нет исключения окна из захвата | — | Windows 10 2004+ умеет `SetWindowDisplayAffinity(hwnd, WDA_EXCLUDEFROMCAPTURE)`; без него любой screen-share показывает пароль. | 🟠 |
| S5 | Пранк-экран «вирус + TON-кошелёк» в релизе | [`#L138-L200`](./pwdg5.11.py#L138) | Сообщение «Вы захвачены вирусом», реальный TON-адрес, `webbrowser.open` при клике. Даже как шутка это: ложные срабатывания AV, жалобы, репутационный риск, риск случайных переводов, конфликт с позиционированием «безопасный офлайн-инструмент». | 🔴 |
| S6 | Нет проверки скомпрометированных паролей | — | NIST SP 800-63B-4 требует сверки с блоклистом; для генератора это опция «не выдавать известные слабые пароли» (HIBP k-anonymity, opt-in). | 🟡 |
| S7 | Нет подписи кода и контрольных сумм | релизы | Неподписанный `--onefile` + UPX = SmartScreen «Unknown publisher» + эвристика AV. Пользователь не может проверить целостность. | 🔴 |
| S8 | Секреты живут в памяти долго | `self.password_label`, clipboard | Python не даёт гарантированного wipe; снижать экспозицию: скрывать через N секунд, не хранить историю, очищать переменные. | 🟡 |
| S9 | Нет `SECURITY.md` и модели угроз | — | Пользователь не понимает гарантии: «нет сети», «нет логов», «пароли не сохраняются». | 🟠 |
| S10 | `grab_set()` без `try/finally` | [`#L144`](./pwdg5.11.py#L144) | Ошибка внутри модального окна оставит приложение в захваченном состоянии. | ⚪ |

**Важно:** отсутствие сетевого кода — сильная сторона. Её нужно зафиксировать в документации
и защитить тестом/CI-проверкой (запрет импорта `socket`, `urllib`, `requests` в core-модулях),
чтобы будущие фичи не протащили телеметрию.

### 3.2 Корректность и баги

| ID | Проблема | Подробности | Приоритет |
|---|---|---|---|
| B1 | Рассинхронизация длины | `update_length_display` использует `int(round(...))`, а `generate_password` — `int(...)` ([`#L321`](./pwdg5.11.py#L321)). Для значения 12.6 на слайдере отображается «13», а генерируется 12. | 🟠 |
| B2 | Шрифт зависит от магического числа 8 | [`if len(pwd_str) == 8`](./pwdg5.11.py#L347) — при 9 символах шрифт снова мелкий, при 8 — крупный. Логика должна зависеть от ширины отрисовки/`wraplength`, иначе длинные пароли выглядят нечитаемо. | 🟡 |
| B3 | `strip()` запрещает пробел как спецсимвол | [`#L330`](./pwdg5.11.py#L330) — пользователь не может добавить пробел в набор, хотя это валидный спецсимвол. Плюс нет дедупликации введённых символов. | 🟡 |
| B4 | Жёстко зашитый фильтр `Il0oO` | [`#L5`](./pwdg5.11.py#L5) — нет переключателя, нельзя получить полный алфавит; цифра `0` и буква `o` исчезают молча. | 🟠 |
| B5 | `quit()` вместо `destroy()` | [`#L105-L106`](./pwdg5.11.py#L105) — корректнее закрывать root и освобождать Toplevel/`after`-колбэки. | ⚪ |
| B6 | `clipboard_append` без `update()` | [`#L360`](./pwdg5.11.py#L360) — на части платформ буфер теряется при выходе; на Windows обычно работает, но надёжнее явный `update()`. | ⚪ |
| B7 | Хак «Show in Taskbar» | [`#L109-L121`](./pwdg5.11.py#L109) — `overrideredirect(False)` возвращает нативную рамку поверх кастомного заголовка; состояние не сохраняется, геометрия жёстко `185x…`. Заменяется треем (`pystray`). | 🟠 |
| B8 | Настройки не сохраняются | — | Тема, длина, наборы символов и таймаут сбрасываются при каждом запуске. Нужен `%APPDATA%\pwdg\settings.json`. | 🟠 |
| B9 | «Settings» отсутствует как функция | 5.10 — заглушка, 5.11 — пранк | Пользователь ждёт настройки, получает шутку/заглушку. | 🔴 |
| B10 | `iconbitmap` не вызывается | — | `icon.ico` используется только как иконка exe; окно показывает стандартное перо Tk. `--add-data "icon;icon"` в батниках вообще не нужно коду. | 🟡 |
| B11 | Меню создаётся на каждый ПКМ и не уничтожается | [`#L124-L136`](./pwdg5.11.py#L124) | Утечка Tk-объектов при сотнях кликов; меню стоит создать один раз. | ⚪ |
| B12 | Нет обработки исключений и логов | `--windowed` | Любая ошибка в exe исчезает молча: пользователь видит «ничего не произошло». Нужен `sys.excepthook` + лог в `%LOCALAPPDATA%`. | 🟠 |
| B13 | Ограничение `maxsize(185, 500)` | [`#L96`](./pwdg5.11.py#L96) | Пароль из 64 символов переносится по `wraplength=160` на 8–10 строк и обрезается по высоте; нельзя расширить окно/шрифт. | 🟠 |
| B14 | Смещение энтропии из-за принудительных классов | [`#L339-L343`](./pwdg5.11.py#L339) | Конструктивный метод «по одному символу каждого класса + добивка» даёт неравномерное распределение; для честного индикатора энтропии нужен rejection sampling либо точный расчёт. | 🟡 |
| B15 | Нет валидации спецсимволов на дубли/пробелы | UI | Дубликаты искажают вероятности; пробел/таб невидимы в Entry. | ⚪ |
| B16 | `after(300, ...)` сбрасывает цвет слишком быстро | [`copy_password`](./pwdg5.11.py#L354) | Визуальный отклик почти незаметен и основан только на цвете (плохо для дальтоников); нужен текст «Copied!». | 🟡 |

### 3.3 UX и доступность

- 🔴 **Нет клавиатурных сценариев.** Ни `Ctrl+G` (generate), ни `Ctrl+C` (copy), ни `Esc`, ни Tab-навигации
  с осмысленным фокусом. Приложение полностью зависит от мыши.
- 🟠 **Окно 185 px с `overrideredirect(True)`** не появляется в Alt+Tab, не имеет системного меню,
  не ресайзится; на 4K-мониторах мелкое и размытое из-за отсутствия DPI-awareness.
- 🟠 **Нет трея/глобального хоткея.** Для утилиты, которая нужна «на 5 секунд», это главный сценарий:
  горячая клавиша → пароль в буфере → автозакрытие.
- 🟠 **Смешение языков.** Интерфейс на английском, пранк-экран и комментарии — на русском.
  Нужна i18n (`en`/`ru`) с автодетектом системной локали.
- 🟠 **Контраст тем не проверен.** Например, `success: #ff69b4` (Pink) и `#ff8c00` (Orange)
  на светлом фоне не проходят WCAG AA (4.5:1) для текста; в Red-теме «успех» красный — семантически
  противоречиво.
- 🟡 **Нет семантики уведомлений**: копирование подтверждается только цветом на 300 мс.
- 🟡 **Нет выбора шрифта/масштаба**, нет режима высокого контраста и учёта системных настроек Windows.
- 🟡 **Нет скринридер-меток** и `takefocus`-политики; кастомный заголовок недоступен с клавиатуры.
- ⚪ **Иконка окна отсутствует** (см. B10), в панели задач при `overrideredirect(True)` приложения нет.
- ⚪ **Темы не имеют превью** — пользователь выбирает по названию, а не по палитре.

### 3.4 Архитектура и инженерия

| ID | Проблема | Последствия |
|---|---|---|
| E1 | Два почти идентичных файла `pwdg5.10.py` / `pwdg5.11.py` | Любой фикс нужно делать дважды; история версий подменена копипастой вместо тегов. |
| E2 | Монолит: UI, темы, генерация, платформенные хаки в одном файле | Невозможно тестировать генератор без Tk; нельзя переиспользовать в CLI/веб. |
| E3 | Нет `pyproject.toml`, зависимостей, версии, метаданных | Нельзя `pip install`, нельзя опубликовать в PyPI, нет единого источника версии. |
| E4 | Нет тестов | Регрессии (B1, B2) обнаруживаются пользователями, а не CI. |
| E5 | Нет линтера/форматтера/типов | Стиль непоследователен (отступы в `toggle_taskbar_visibility` — 3 пробела), ошибки ловятся глазами. |
| E6 | Нет CI/CD | Сборка, zip и загрузка релиза — вручную; человеческий фактор. |
| E7 | `pwdg.spec` и `.bat` дублируют параметры сборки | Они разъедутся: spec уже включает `datas`, батник 5.10 — нет. |
| E8 | Батники создают venv без pin-ов | `pip`/`pyinstaller` не зафиксированы → сборка невоспроизводима у другого человека. |
| E9 | `upx=True` | UPX повышает вероятность ложных срабатываний антивирусов и ломает воспроизводимость. |
| E10 | Нет `.editorconfig`, `pre-commit` | Разные переводы строк, отступы, EOL в `.py`. |
| E11 | `.gitattributes` покрывает только `.bat` | Для `.py` не задан `eol=lf`, для изображений — явный binary. |
| E12 | Медиа в истории репозитория | ≈9,2 МиБ; клонирование тянет видео, которое не нужно для сборки. |

### 3.5 GitHub и дистрибуция

| ID | Проблема | Что сделать |
|---|---|---|
| G1 | README 189 байт: нет описания фич, требований, скриншотов, инструкции сборки, security-модели | Переписать; добавить badges, hero-GIF, таблицу тем, раздел «Безопасность», «Сборка», «Roadmap». |
| G2 | Нет topics и homepage | `password-generator`, `password`, `security`, `python`, `tkinter`, `windows`, `passphrase`, `diceware`, `csprng`, `offline`, `privacy`, `portable`. Homepage → GitHub Pages demo. |
| G3 | Теги `5.10`/`5.11` без префикса `v` | Перейти на SemVer: `v5.12.0`, `v6.0.0`; старые теги не трогать. |
| G4 | Заметки к релизам — шутки без changelog, без SHA-256, без «что сломалось/исправлено» | Шаблон релиза: Added / Changed / Fixed / Security / Checksums / Install. |
| G5 | Битая ссылка в issue #1: `…/5.11/pwdg5.11.zip` → **404** (реальный ассет — `pwdg5.11.winx64.zip`) | Исправить комментарий, закрепить правило «ссылки только на Releases page». |
| G6 | Нет `SECURITY.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, `CODE_OF_CONDUCT.md` | Добавить; SECURITY — с моделью угроз и способом ответственного раскрытия. |
| G7 | Нет шаблонов issue/PR, `CODEOWNERS`, Dependabot | Стандартный `.github/`-набор. |
| G8 | Нет Actions: ни тестов, ни сборки, ни релиза, ни CodeQL | 3 workflow: `ci.yml`, `release.yml`, `pages.yml`. |
| G9 | Нет подписи и attestation для бинарников | SignPath/Azure Trusted Signing + `actions/attest-build-provenance` (SLSA). |
| G10 | Неподписанный `--onefile` + UPX | SmartScreen и AV; публиковать также `--onedir` вариант и `upx=False`. |
| G11 | `pwdg.exe` одинаков для всех версий | Именовать артефакты `pwdg-5.12.0-win64.zip`, внутри `pwdg.exe` + `LICENSE` + `README.txt`. |
| G12 | Нет version resource в exe | В свойствах файла пусто: нет версии, компании, описания. Добавить `--version-file`. |
| G13 | История коммитов неинформативна | Дальше — Conventional Commits; старую историю не переписывать. |
| G14 | Дубликат `icon.ico` | Удалить один путь, обновить spec/батники. |
| G15 | Wiki включена, но пустая; Discussions выключены | Включить Discussions для вопросов или отключить wiki. |

### 3.6 Продукт в контексте 2026

Что изменилось на рынке генераторов паролей и что из этого следует для `pwdg`:

1. **Пароли никуда не ушли, но изменился дефолт.** Passkeys вытесняют пароли в потребительских сервисах,
   однако пароли остаются для legacy-систем, локального шифрования, Wi-Fi, PIN, licence keys.
   Отдельный генератор должен быть **быстрым и офлайновым**, а не «ещё одним сайтом».
2. **NIST SP 800-63B-4 (июль 2025)** сместил акцент: для однофакторных паролей минимум —
   **15 символов** (для MFA допускается 8), правила композиции и принудительная ротация **запрещены**
   (`SHALL NOT`), обязательна проверка по блоклистам скомпрометированных паролей, максимум — не менее
   64 символов. Вывод: **дефолт 16–20 символов**, правила состава — опциональный
   «compatibility»-пресет, а не основа.
3. **Энтропия важнее «сложности на глаз».** Пользователи и ревьюеры ждут оценки в битах и времени перебора;
   «12 символов, заглавные+цифры» без оценки выглядит устаревшим.
4. **Passphrase-режим — стандарт ожиданий.** EFF large wordlist: 7776 слов ≈ 12,9 бит/слово;
   6 слов ≈ 77 бит при запоминаемости на порядок лучше случайной строки. Diceware-режим есть в KeePassXC,
   Bitwarden, 1Password — его отсутствие заметно.
5. **Гигиена секретов = часть продукта.** Автоочистка clipboard, скрытие по умолчанию,
   исключение окна из screen capture, отсутствие истории/логов, явная политика «no telemetry» —
   это то, что сейчас проверяют в security-обзорах.
6. **Интеграции решают.** CLI, глобальный хоткей, трей, QR-код для переноса на телефон,
   экспорт в менеджер паролей — то, чем standalone-утилита отличается от встроенного генератора браузера.
7. **Проверка утечек стала бесплатной и приватной.** HIBP Pwned Passwords Range API (k-anonymity:
   передаются только первые 5 символов SHA-1) позволяет предупредить «этот пароль уже в утечках»
   без отправки самого пароля.
8. **AI-контекст.** Пользователи всё чаще просят пароли у LLM — это опасная практика;
   README должен явно говорить: «генерируйте только CSPRNG-инструментом, не в чате».
9. **Дистрибуция сместилась к пакетным менеджерам.** winget/scoop/Store дают доверие и обновления;
   portable zip остаётся, но перестаёт быть единственным каналом.
10. **Веб-версия без установки** (PWA на `crypto.getRandomValues`) — лучший способ получить
    кроссплатформенность и трафик при нулевой стоимости хостинга на GitHub Pages.

### 3.7 Сводная оценка

| Область | Оценка | Ключевой аргумент |
|---|---:|---|
| Безопасность | 3/10 | нет CSPRNG, нет гигиены clipboard/экрана, пранк в релизе |
| Корректность | 5/10 | логика рабочая, но есть B1/B2/B4 |
| UX | 5/10 | быстрый основной сценарий, но нет настроек/хоткеев/трея |
| Код | 4/10 | монолит, дубли, нет типов и тестов |
| Документация | 2/10 | README 189 байт |
| CI/CD | 0/10 | отсутствует полностью |
| Дистрибуция | 3/10 | zip + unsigned onefile |
| Доступность | 2/10 | нет клавиатуры, контраста, DPI, скринридеров |
| Продукт/рынок | 4/10 | нет passphrase/энтропии/CLI/веба |
| **Итого** | **3,1/10** | среднее по девяти областям |

---

## 4. Приоритеты

### P0 — сделать в первые 2 недели (доверие и безопасность)

1. Убрать пранк-экран из релизной сборки; вернуть настоящие настройки.
2. Перевести генерацию на `secrets` (CSPRNG) и добавить property-тесты.
3. Автоочистка буфера обмена + скрытие пароля по умолчанию.
4. Переписать README, добавить SECURITY.md и модель угроз.
5. CI: линт + тесты на Windows; релиз с SHA-256.

### P1 — 1–2 месяца (продукт)

6. Модульная архитектура (`core`/`ui`/`platform`/`i18n`), один источник версии.
7. Passphrase-режим (EFF), PIN-режим, индикатор энтропии.
8. Пресеты политик (NIST 16+, Windows AD, PCI DSS, legacy-compat).
9. Персистентные настройки, горячие клавиши, DPI-awareness, трей.
10. CLI + PyPI-пакет.

### P2 — 3+ месяца (платформа)

11. Подпись кода, attestations, winget/scoop, `--onedir` сборка.
12. HIBP-проверка (opt-in), QR-код, batch-генерация, экспорт.
13. PWA-версия на GitHub Pages.
14. Кроссплатформенность (Linux/macOS) или Tauri-оболочка.

---

## 5. Видение

### 5.1 Позиционирование

> **pwdg — офлайн-генератор паролей и парольных фраз для Windows, который объясняет, насколько
> сгенерированный секрет стоек, и не оставляет следов: без сети, без истории, без телеметрии,
> с автоочисткой буфера и защитой от захвата экрана.**

Три ценности, которые должны читаться в README за 10 секунд:

1. **Приватность** — ни одного сетевого запроса (кроме opt-in HIBP), ничего не сохраняется.
2. **Понятная стойкость** — биты энтропии и оценка времени перебора, а не «на глаз».
3. **Скорость** — глобальный хоткей, трей, пароль уже в буфере; окно закрывается само.

### 5.2 Три горизонта

| Горизонт | Релиз | Срок | Результат |
|---|---|---|---|
| **Trust & Hygiene** | `v5.12.0` | 2 недели | безопасный генератор, честный README, CI, подписанные артефакты |
| **Core** | `v6.0.0` | 4–6 недель | модульная архитектура, passphrase, энтропия, пресеты, CLI |
| **Pro** | `v6.1.0` | 4–6 недель | трей, хоткей, HIBP, QR, batch, подпись, пакетные менеджеры |
| **Platform** | `v7.0.0` | 3+ месяца | PWA/веб, кроссплатформа, encrypted export, локали |

### 5.3 Анти-цели (чего не делать)

- ❌ **Никакой телеметрии, аналитики, «анонимной статистики», сетевых запросов по умолчанию.**
- ❌ **Не хранить сгенерированные пароли** (ни в файле, ни в реестре, ни в облаке).
- ❌ **Не генерировать пароли через LLM/сервер** — только локальный CSPRNG.
- ❌ **Не добавлять фейковые «вирусы», угрозы, обратный отсчёт и крипто-кошельки** в релизы.
- ❌ **Не внедрять «покупку PRO»/подписку** в утилиту, которая позиционируется как приватная.
- ❌ **Не превращать приложение в менеджер паролей** без шифрованного хранилища и модели угроз.

---

## 6. Дорожная карта коммитов

Формат — [Conventional Commits](https://www.conventionalcommits.org/). Каждый коммит атомарен,
проходит CI, обновляет `CHANGELOG.md` (если меняет поведение) и имеет Definition of Done.

### 6.1 `v5.12.0` — «Доверие и гигиена» (2 недели)

Цель: убрать всё, что мешает доверять генератору, и заложить инженерный фундамент.

| # | Сообщение коммита | Что делает | DoD |
|---|---|---|---|
| 1 | `chore(repo): add .editorconfig and normalize line endings` | единый стиль, LF для `.py`, CRLF для `.bat` | `git diff --check` чист, батники работают |
| 2 | `chore(repo): add pyproject.toml with ruff, mypy and pytest` | единый конфиг инструментов | `ruff check`, `mypy`, `pytest` запускаются |
| 3 | `chore(repo): remove duplicate icon.ico` | оставить `icon/icon.ico` или корневой | spec/батники обновлены, сборка проходит |
| 4 | `refactor(settings)!: remove prank screen and restore settings dialog` | убрать «вирус», вернуть настоящие настройки (тема, длина, классы, clipboard timeout) | UI не содержит TON/угроз; настройки открываются по ПКМ |
| 5 | `feat(security): use secrets.SystemRandom for password generation` | CSPRNG для выбора/добивки/перемешивания | property-тест: выборка не из `random`; ревью кода |
| 6 | `fix(generator): align slider rounding between display and generation` | один источник длины (`round`) | тест на 12.6 → 13 |
| 7 | `fix(ui): size password font from rendered width, not length == 8` | убрать магическое 8 | визуальная проверка 8/16/64 |
| 8 | `fix(ui): destroy root on exit and flush clipboard` | корректное завершение | процесс завершается без «висящих» окон |
| 9 | `feat(settings): persist settings to %APPDATA%/pwdg/settings.json` | сохранение темы/длины/наборов | перезапуск сохраняет состояние |
| 10 | `feat(security): auto-clear clipboard after configurable timeout` | очистка только если в буфере всё ещё наш пароль | ручной тест + unit-тест логики |
| 11 | `feat(ui): add Ctrl+G, Ctrl+C and Escape shortcuts` | клавиатурные сценарии | тест через `event_generate` |
| 12 | `feat(ui): hide password by default and add reveal toggle` | скрытие + кнопка «показать» | нет утечки при скриншоте по умолчанию |
| 13 | `feat(platform): enable Per-Monitor V2 DPI awareness` | `SetProcessDpiAwarenessContext` | на 150 %/200 % нет размытия |
| 14 | `test: add property tests for length, classes and alphabet` | hypothesis: длина, классы, запрещённые символы | 100 % прохождение, покрытие core ≥ 90 % |
| 15 | `ci: add Windows workflow for ruff, mypy and pytest` | `.github/workflows/ci.yml` | зелёный статус на PR |
| 16 | `ci: build zip artifacts and upload SHA256SUMS on tag` | `release.yml`, артефакты + суммы | тег создаёт релиз с `.sha256` |
| 17 | `docs: rewrite README with features, screenshots, security model and build guide` | README v2 + `README.ru.md` | 10-секундный тест понимания |
| 18 | `docs: add SECURITY.md with threat model and no-telemetry statement` | модель угроз, раскрытие уязвимостей | SECURITY.md в корне, ссылка из README |
| 19 | `docs: add CHANGELOG, CONTRIBUTING and issue/PR templates` | `.github/`, Keep a Changelog | шаблоны применяются на GitHub |
| 20 | `chore(release): tag v5.12.0` | SemVer, заметки релиза, checksums | релиз опубликован, ссылки живые |

### 6.2 `v6.0.0` — «Ядро» (4–6 недель)

Цель: отделить генерацию от UI, добавить современные режимы и честную оценку стойкости.

| # | Сообщение коммита | Что делает |
|---|---|---|
| 21 | `refactor!: split monolithic script into pwdg package` | `pwdg/core`, `pwdg/ui`, `pwdg/platform`, `pwdg/i18n`; точка входа `pwdg/__main__.py` |
| 22 | `feat(core): introduce GeneratorPolicy dataclass` | длина, классы, алфавит, исключения, режим, separator |
| 23 | `feat(core): add entropy calculation in bits` | точная формула для политики + округление вниз |
| 24 | `feat(core): implement unbiased class-constrained generation` | rejection sampling; fallback с документированной погрешностью |
| 25 | `feat(core): add passphrase mode with EFF large wordlist` | 7776 слов, separator, capitalize, add-digit; атрибуция лицензии |
| 26 | `feat(core): add PIN mode with weak-PIN rejection` | запрет `0000`, `1234`, повторяющихся паттернов |
| 27 | `feat(core): add policy presets (NIST, Windows AD, PCI DSS, legacy)` | NIST 16+, AD 12+3 класса, PCI 12+, max-compat без спецсимволов |
| 28 | `feat(core): make lookalike filtering configurable` | `exclude_lookalikes`, `exclude_ambiguous`, `exclude_shell_unsafe` |
| 29 | `feat(ui): rebuild window with responsive layout` | `customtkinter` или ttk + ресайз, min 320 px, max height без обрезки |
| 30 | `feat(ui): add strength meter with bits and crack-time` | пороги 50/70/90 бит, модель 10¹² попыток/с |
| 31 | `feat(ui): add policy preset selector and charset editor` | пресеты + кастомный набор с дедупликацией |
| 32 | `feat(ui): show copy toast with countdown` | «Copied! Clears in 30s» + отмена |
| 33 | `feat(ui): add high-contrast and colorblind-safe themes` | пересчёт контраста, тест ≥ 4.5:1 |
| 34 | `feat(ui): add keyboard navigation and screen-reader labels` | `takefocus`, `underline`, mnemonic, `name`-атрибуты |
| 35 | `feat(i18n): add en/ru locales with system auto-detect` | JSON-словари, `--lang` в CLI |
| 36 | `feat(cli): add pwdg command with --length/--passphrase/--copy/--json` | `python -m pwdg`; коды возврата |
| 37 | `build: add version resource and switch UPX off` | `--version-file`, `upx=False`, `--onedir` + `--onefile` |
| 38 | `test: add golden tests for presets, entropy and CLI` | фиксированные политики → проверяемые диапазоны |
| 39 | `docs: document architecture and policy semantics` | `docs/ARCHITECTURE.md`, таблица пресетов |
| 40 | `chore(release): tag v6.0.0` | breaking change: удалён `pwdg5.11.py`, миграция в README |

### 6.3 `v6.1.0` — «Профи» (4–6 недель)

| # | Сообщение коммита | Что делает |
|---|---|---|
| 41 | `feat(win): exclude window from screen capture` | `SetWindowDisplayAffinity` + graceful fallback |
| 42 | `feat(win): add global hotkey Ctrl+Alt+P` | `RegisterHotKey` + обработка конфликтов |
| 43 | `feat(tray): replace taskbar toggle with system tray icon` | `pystray`; меню Generate/Copy/Settings/Exit |
| 44 | `feat(security): add opt-in HIBP k-anonymity check` | SHA-1 prefix 5, `Add-Padding: true`, только при включении |
| 45 | `feat(ui): add batch generation with CSV export` | N паролей, таблица, копирование выбранного |
| 46 | `feat(ui): add QR code for phone transfer` | `qrcode` + Pillow, QR на 2-й вкладке |
| 47 | `feat(ui): add opt-in in-memory history with auto-wipe` | без диска, очистка при выходе/таймауте |
| 48 | `feat(update): add opt-in update check via GitHub Releases API` | без автоскачивания; только уведомление |
| 49 | `chore(build): sign Windows binaries` | SignPath/Azure Trusted Signing; fallback — self-signed + инструкция |
| 50 | `chore(ci): add SBOM, artifact attestations and CodeQL` | CycloneDX, `attest-build-provenance`, CodeQL Python |
| 51 | `chore(ci): add Dependabot, secret scanning and branch protection` | обновления, push protection, required checks |
| 52 | `feat(packaging): add winget, scoop and chocolatey manifests` | установка и обновления через менеджеры |
| 53 | `docs: publish threat model, privacy statement and FAQ` | почему нет сети/логов, как проверить сборку |
| 54 | `chore(release): tag v6.1.0` | заметки + checksums + подпись |

### 6.4 `v7.0.0` — «Платформа» (3+ месяца, опционально)

| # | Сообщение коммита | Что делает |
|---|---|---|
| 55 | `feat(web): add offline PWA generator` | `crypto.getRandomValues`, service worker, GitHub Pages |
| 56 | `feat(web): share generator core via WASM/Pyodide` | единая логика и тесты для web/desktop |
| 57 | `feat(export): add encrypted vault export (age/KDBX)` | opt-in, только по явному действию |
| 58 | `feat(platform): add Linux and macOS builds` | Tk/ttk + CI matrix; или Tauri-оболочка |
| 59 | `feat(i18n): add Spanish, German and Portuguese locales` | community-переводы |
| 60 | `chore(build): verify reproducible builds in CI` | сравнение хешей двух независимых сборок |
| 61 | `docs: publish English documentation site` | GitHub Pages + search |

### 6.5 Быстрые победы на сегодня (≈2 часа)

Если хочется начать прямо сейчас — эти пять изменений дают максимум эффекта на строку кода:

1. `import secrets` вместо `random` + `secrets.SystemRandom()` — 4 строки.
2. Удалить `WALLET_ADDRESS` и тело `open_settings` с пранком — минус ~65 строк риска.
3. Добавить `self.master.after(30_000, clear_clipboard)` с проверкой содержимого.
4. README: 40 строк с фичами, скриншотом, предупреждением «пароли не сохраняются».
5. `.github/workflows/ci.yml`: `ruff check . && pytest -q` на `windows-latest`.

---

## 7. Целевая архитектура

### 7.1 Структура репозитория

```text
pwdg/
├── .github/
│   ├── workflows/
│   │   ├── ci.yml
│   │   ├── release.yml
│   │   └── pages.yml
│   ├── ISSUE_TEMPLATE/{bug.yml,feature.yml,config.yml}
│   └── pull_request_template.md
├── src/pwdg/
│   ├── __init__.py            # __version__
│   ├── __main__.py            # GUI entrypoint
│   ├── cli.py                 # CLI entrypoint
│   ├── core/
│   │   ├── policy.py          # GeneratorPolicy, presets
│   │   ├── generator.py       # secrets-based generation
│   │   ├── passphrase.py      # EFF wordlist
│   │   ├── entropy.py         # биты + оценка перебора
│   │   └── wordlists/eff_large.txt
│   ├── ui/
│   │   ├── app.py
│   │   ├── themes.py
│   │   └── widgets.py
│   ├── platform/
│   │   ├── clipboard.py       # автоочистка
│   │   └── win32.py           # DPI, hotkey, capture exclusion, tray
│   └── i18n/{en.json,ru.json}
├── tests/
│   ├── test_generator.py
│   ├── test_entropy.py
│   ├── test_passphrase.py
│   ├── test_policy.py
│   └── test_cli.py
├── docs/{ARCHITECTURE.md,THREAT_MODEL.md,PRIVACY.md}
├── assets/{icon.ico,screenshots}
├── pyproject.toml
├── pwdg.spec
├── CHANGELOG.md
├── SECURITY.md
├── CONTRIBUTING.md
├── ROADMAP.md
├── README.md
└── LICENSE
```

### 7.2 Ключевые решения (эскизы кода)

**CSPRNG + несмещённая генерация с гарантией классов:**

```python
import secrets

def generate(policy: GeneratorPolicy) -> str:
    required = [cs for cs in policy.enabled_classes if cs]
    for _ in range(10_000):
        pwd = "".join(secrets.choice(policy.pool) for _ in range(policy.length))
        if all(any(c in cs for c in pwd) for cs in required):
            return pwd
    return _constructive_fallback(policy)  # документированная погрешность
```

**Энтропия (для классов без пересечений):**

```python
from math import log2
from itertools import combinations

def entropy_bits(policy: GeneratorPolicy) -> float:
    n, k = len(policy.pool), policy.length
    total = 0
    classes = policy.enabled_classes
    for r in range(len(classes) + 1):
        for combo in combinations(classes, r):
            sign = -1 if r % 2 else 1
            total += sign * (n - sum(len(c) for c in combo)) ** k
    return log2(total) if total > 0 else 0.0
```

**Автоочистка буфера:**

```python
def copy_with_ttl(root, password: str, ttl_ms: int = 30_000) -> None:
    root.clipboard_clear()
    root.clipboard_append(password)
    root.update()

    def clear():
        try:
            same = root.clipboard_get() == password
        except tk.TclError:  # буфер пуст или занят другим приложением
            same = False
        if same:
            root.clipboard_clear()
            root.update()
    root.after(ttl_ms, clear)
```

**Исключение окна из захвата (Windows 10 2004+):**

```python
import ctypes
WDA_EXCLUDEFROMCAPTURE = 0x00000011

def exclude_from_capture(hwnd: int) -> bool:
    return bool(ctypes.windll.user32.SetWindowDisplayAffinity(hwnd, WDA_EXCLUDEFROMCAPTURE))
```

**Passphrase-режим:**

```python
def passphrase(words: int = 6, sep: str = "-") -> str:
    return sep.join(secrets.choice(EFF_WORDS) for _ in range(words))
# 7776 слов → 12.93 бит/слово; 6 слов ≈ 77.6 бит
```

**Настройки:**

```json
{
  "schema": 1,
  "language": "ru",
  "theme": "Cyber",
  "length": 20,
  "classes": {"upper": true, "lower": true, "digits": true, "special": false},
  "special_chars": "!@#$%^&*()_+-",
  "exclude_lookalikes": true,
  "clipboard_ttl_sec": 30,
  "hide_by_default": true,
  "hibp_check": false
}
```

---

## 8. QA и релизный процесс

### 8.1 Тесты

- **Unit:** политики, энтропия, пресеты, парсинг спецсимволов (дедупликация, пробелы).
- **Property-based (hypothesis):** длина всегда равна запрошенной; каждый включённый класс
  присутствует; запрещённые символы отсутствуют; алфавит — подмножество разрешённого.
- **Statistical (опционально):** хи-квадрат на равномерность для больших выборок.
- **Golden:** фиксированные политики → проверка диапазонов энтропии, а не конкретных строк.
- **UI smoke:** `event_generate` для Ctrl+G/Ctrl+C; проверка, что пароль скрыт по умолчанию.
- **Contrast:** автоматическая проверка WCAG AA для каждой темы.
- **No-network:** тест, что core-модули не импортируют `socket`, `urllib`, `requests`.

### 8.2 CI

```yaml
# .github/workflows/ci.yml (эскиз)
name: ci
on: [push, pull_request]
jobs:
  test:
    runs-on: windows-latest
    strategy:
      matrix:
        python-version: ["3.11", "3.12", "3.13"]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-python@v5
        with: {python-version: "${{ matrix.python-version }}"}
      - run: pip install -e .[dev]
      - run: ruff check .
      - run: mypy src
      - run: pytest -q --cov=pwdg --cov-fail-under=85
```

### 8.3 Release checklist

- [ ] `CHANGELOG.md` обновлён, версия поднята в одном месте (`src/pwdg/__init__.py`).
- [ ] Тесты, линт, типы зелёные на всех поддерживаемых Python.
- [ ] Собраны `--onedir` и `--onefile`; `upx=False`; version-resource заполнен.
- [ ] `SHA256SUMS` сгенерирован и приложен к релизу.
- [ ] Бинарники подписаны; attestation опубликован.
- [ ] VirusTotal: 0 детекций (или объяснённые ложные срабатывания).
- [ ] Заметки релиза по шаблону Added/Changed/Fixed/Security/Install.
- [ ] Проверены ссылки из README и заметок (нет 404).
- [ ] Тег `vX.Y.Z` создан с аннотацией.

---

## 9. GitHub-настройки и документация

### 9.1 Метаданные

- **Description:** `Offline password & passphrase generator for Windows — CSPRNG, entropy meter, 10 themes, no telemetry.`
- **Topics:** `password-generator`, `password`, `passphrase`, `diceware`, `security`, `privacy`,
  `offline`, `csprng`, `python`, `tkinter`, `windows`, `portable`.
- **Homepage:** ссылка на GitHub Pages (демо/документация).
- **Discussions:** включить для вопросов; wiki — удалить или наполнить.

### 9.2 Файлы, которых не хватает

| Файл | Зачем |
|---|---|
| `README.md` + `README.ru.md` | витрина проекта, 10-секундное понимание |
| `CHANGELOG.md` | Keep a Changelog + SemVer |
| `SECURITY.md` | модель угроз, раскрытие, «no telemetry» |
| `CONTRIBUTING.md` | как собрать, стиль, тесты, коммиты |
| `CODE_OF_CONDUCT.md` | Contributor Covenant |
| `.github/ISSUE_TEMPLATE/*` | баг/фича с обязательными полями (версия, ОС, шаги) |
| `.github/pull_request_template.md` | чеклист тестов и changelog |
| `docs/THREAT_MODEL.md` | что защищаем и от кого |
| `docs/PRIVACY.md` | какие данные не собираются |
| `docs/ARCHITECTURE.md` | слои, зависимости, инварианты |
| `CODEOWNERS`, `dependabot.yml` | сопровождение |

### 9.3 README — структура

1. Заголовок + один абзац + badges (CI, release, license, downloads).
2. Hero-GIF (сжатый, ≤ 5 МБ) + 3 скриншота тем.
3. Features (8–10 пунктов, с акцентом на офлайн/энтропию/passphrase).
4. Install: portable zip, winget, scoop; SmartScreen-предупреждение и объяснение.
5. Usage: Generate/Copy, горячие клавиши, трей.
6. Security model: CSPRNG, автоочистка, нет сети/логов, ограничения.
7. Build from source: `pip install -e .`, `pyinstaller pwdg.spec`.
8. Roadmap → `ROADMAP.md`; Contributing; License.
9. Русская версия — `README.ru.md`.

---

## 10. KPI

| Метрика | Сейчас | Через 3 месяца | Через 12 месяцев |
|---|---:|---:|---:|
| Покрытие тестами core | 0 % | ≥ 85 % | ≥ 90 % |
| Ложные срабатывания AV (VirusTotal) | неизвестно | 0–2 | 0 |
| Звёзды GitHub | 1 | 15 | 75 |
| Скачивания релизов / мес. | ~2–3 | 50 | 300 |
| Открытые issues без ответа > 7 дней | — | 0 | 0 |
| Время сборки релиза вручную | ~30 мин | 0 (CI) | 0 (CI) |
| Бинарники с подписью и checksums | 0 % | 100 % | 100 % |
| Поддерживаемые Python | 3.11+ (факт.) | 3.11–3.13 | 3.12–3.14 |
| Размер репозитория | ≈9,2 МиБ | без роста | без роста |

---

## 11. Риски и анти-цели

| Риск | Вероятность | Влияние | Митигация |
|---|---|---|---|
| Пранк-экран приведёт к жалобам/бану AV | средняя | высокое | удалить в `v5.12.0`, объяснить в CHANGELOG |
| Нет сертификата подписи (Azure Trusted Signing требует истории) | высокая | среднее | SignPath OSS, self-signed + инструкция, публикация SHA-256 |
| Scope creep: превращение в менеджер паролей | средняя | высокое | анти-цели, жёсткое «нет» облаку/синхронизации |
| PyInstaller + UPX = AV FP | высокая | среднее | `upx=False`, `--onedir` вариант, attestations |
| Соло-сопровождение выгорает | средняя | среднее | маленькие релизы, автоматизация, шаблоны |
| Лицензия EFF wordlist при бандлинге | низкая | низкое | указать атрибуцию (CC BY 3.0) в `NOTICE` |
| HIBP-запрос утечёт пароль | низкая | высокое | k-anonymity, opt-in, `Add-Padding`, тест на отсутствие полного хеша |
| Ломающие изменения в `v6.0.0` | высокая | низкое | major-версия, раздел «Migration» в CHANGELOG |

**Анти-цели:** телеметрия, облако, хранение паролей, LLM-генерация, фейковые угрозы/кошельки,
монетизация подпиской, превращение в полноценный password manager.

---

## 12. Стандарты и источники

- **NIST SP 800-63B-4** (июль 2025, заменяет 800-63B): минимум 15 символов для однофакторных паролей
  (8 — для MFA), запрет правил композиции (`SHALL NOT`) и принудительной ротации, проверка
  по блоклистам, поддержка паролей до ≥ 64 символов —
  <https://pages.nist.gov/800-63-4/sp800-63b/authenticators/#password>
- **OWASP Authentication Cheat Sheet / Password Storage Cheat Sheet** — <https://cheatsheetseries.owasp.org/>
- **EFF Dice-Generated Passphrases** (wordlist 7776 слов, CC BY 3.0) — <https://www.eff.org/dice>
- **Have I Been Pwned — Pwned Passwords (k-anonymity)** — <https://haveibeenpwned.com/API/v3#PwnedPasswords>
- **Python `secrets`** — <https://docs.python.org/3/library/secrets.html>
- **Python `random` (не для безопасности)** — <https://docs.python.org/3/library/random.html>
- **zxcvbn** (оценка стойкости) — <https://github.com/dropbox/zxcvbn>
- **PyInstaller** (spec, version-file, UPX) — <https://pyinstaller.org/en/stable/>
- **GitHub Artifact Attestations / SLSA** — <https://docs.github.com/actions/using-workflows/using-artifact-attestations>
- **SignPath.io для OSS** — <https://signpath.io/>
- **Microsoft `SetWindowDisplayAffinity` / `WDA_EXCLUDEFROMCAPTURE`** —
  <https://learn.microsoft.com/windows/win32/api/winuser/nf-winuser-setwindowdisplayaffinity>
- **Conventional Commits** — <https://www.conventionalcommits.org/>
- **Keep a Changelog / SemVer** — <https://keepachangelog.com/>, <https://semver.org/>

---

## Приложение A. Чеклист «готов ли релиз к публикации»

- [ ] Ни одной строки, упоминающей «вирус», «кошелёк», «TON», «переведите» в коде и UI.
- [ ] Генерация использует только `secrets` (проверяется тестом/грепом в CI).
- [ ] Буфер обмена очищается по таймауту; пароль скрыт по умолчанию.
- [ ] Пароль не пишется в логи, файлы, реестр, сеть.
- [ ] README содержит раздел «Безопасность» и «Ограничения».
- [ ] Релиз содержит `SHA256SUMS` и заполненные заметки.
- [ ] Ссылки в README и issue проверены (нет 404).
- [ ] Тесты, линт и типы зелёные в CI.
- [ ] `CHANGELOG.md` и версия обновлены.

---

## Приложение B. Первые 10 коммитов, если начинать завтра

```text
1.  chore(repo): add .editorconfig and normalize line endings
2.  chore(repo): add pyproject.toml with ruff, mypy and pytest
3.  refactor(settings)!: remove prank screen and restore settings dialog
4.  feat(security): use secrets.SystemRandom for password generation
5.  fix(generator): align slider rounding between display and generation
6.  feat(security): auto-clear clipboard after configurable timeout
7.  feat(ui): hide password by default and add reveal toggle
8.  test: add property tests for length, classes and alphabet
9.  ci: add Windows workflow for ruff, mypy and pytest
10. docs: rewrite README with features, screenshots and security model
```

После них проект перестаёт быть «демо с шуткой» и становится генератором, которому можно доверять.
