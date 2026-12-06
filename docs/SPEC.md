# pwdg 27.2.1 — спецификация Go-переписывания

Контракт для всех агентов сворма. Код должен собираться под
`GOOS=windows GOARCH=amd64 CGO_ENABLED=0` и проходить `go vet ./...` и `go test ./...`.

## 0. Жёсткие правила

1. Только Windows x64, GUI на `github.com/lxn/walk` (уже в `go.mod`).
2. **Никакой сети.** Ни `net`, ни `net/http`, ни телеметрии — даже в опциональных путях.
3. **Никакого сохранения паролей** на диск/в реестр/в логи. В `%APPDATA%\pwdg\settings.json` живут только настройки.
4. Генерация — только `crypto/rand` (через `crypto/rand` напрямую, не `math/rand`).
5. Не менять файлы вне своей зоны ответственности. Общие контракты (`internal/core/policy.go`,
   `internal/theme/theme.go`, `internal/config/config.go`) уже написаны — использовать как есть.
6. `gofmt` обязателен. Комментарии и сообщения UI — по-английски; шутка-окно может быть на русском.
7. Никаких `git`-команд.

## 1. Структура

```
main.go                      точка входа, разбор флагов, запуск GUI или CLI
internal/core/               генерация, энтропия, passphrase, PIN, пресеты (чистые функции)
internal/core/wordlists/     eff_large_wordlist.txt (7776 слов, уже лежит)
internal/theme/              палитры 10 тем (готово)
internal/config/             settings.json (готово)
internal/win32/              clipboard, hotkey, dpi, capture, tray-хелперы
internal/ui/                 окно, раскладка, диалоги, меню
internal/pkcert/             сертификаты X.509 + пост-квантовые ключи ML-KEM
internal/cli/                консольный режим
docs/                        ARCHITECTURE.md и прочее
```

## 2. Геометрия (ГЛАВНОЕ — дизайн должен совпасть)

Логические пиксели при 96 DPI. Окно **без системной рамки**, перетаскивание за заголовок.

| Элемент | x, y | ширина × высота |
|---|---|---|
| Окно (клиентская часть) | 200, 200 (по умолчанию) | 185 × 280, min 185×250, max 185×500 |
| Заголовок (фон #333333) | 0, 0 | 185 × 27 |
| Иконка приложения | 8, 5 | 16 × 16 (из icon/icon.ico) |
| Текст заголовка `pwdg 27.2.1` | 31, 0 | 116 × 27 (Segoe UI 10 bold, белый) |
| Кнопка ✖ | 159, 1 | 26 × 25 |
| Тело (отступы) | 10, 37 | 165 × 233 |
| Блок длины | 0, 5 | 165 × 35 |
| ・`Length: N` | 53, 0 | 59 × 19 (по центру) |
| ・слайдер 8…64 | 0, 19 | 165 × 16 |
| Блок классов | 0, 50 | 165 × 42 |
| ・`A-Z` | 0, 0 | 41 × 21 |
| ・`a-z` | 41, 0 | 37 × 21 |
| ・`0-9` | 0, 21 | 38 × 21 |
| ・`Special` | 41, 21 | 58 × 21 |
| Блок ввода | 0, 100 | 165 × 31 |
| ・поле спецсимволов | 0, 5 | 132 × 21 |
| ・кнопка `+` (темы) | 137, 0 | 28 × 31 |
| Блок кнопок | 0, 141 | 165 × 31 |
| ・`Generate` | 0, 0 | 82 × 31 |
| ・`Copy` | 84, 0 | 81 × 31 |
| Пароль | 0, 187 | 165 × 21 (Consolas 10 bold; 14 bold при длине ровно 8) |

Координаты блоков — абсолютные внутри тела; координаты внутри блока — относительные.
Точки шрифтов Tk → очки walk: 10 → 10 pt, 9 → 9 pt, 14 → 14 pt.

## 3. Поведение

- **Generate** (кнопка, Ctrl+G, клик средней кнопкой мыши в любом месте окна) — новый пароль по текущим настройкам.
- **Copy** (кнопка, Ctrl+C) — в буфер, подсветка `Palette.Success` на 0.9 с, затем автоочистка буфера через `ClipboardTTLSeconds` (только если в буфере всё ещё наш пароль).
- **Наведение мыши** — пароль перегенерируется, троттлинг 150 мс, молча (без диалогов).
- **Скрытие** — если `HideByDefault`, показывать `••••••`; зажать ЛКМ на строке пароля — показать, отпустить — скрыть.
- **Слайдер** — обновляет `Length: N`; при отпускании генерирует.
- **Кнопка `+`** — всплывающее окно со списком 10 тем (по одной кнопке на тему), выбор применяется сразу.
- **ПКМ** — контекстное меню: Generate, Copy, Settings…, Fun, Exit.
- **✖** — закрыть приложение и завершить процесс. Скрытие в трей — по `Esc` или через меню трея.
- **Esc** — скрыть окно в трей; процесс продолжает работать.
- **Перетаскивание** — за область заголовка.
- **Settings…** — настоящее диалоговое окно (тема, длина, классы, спецсимволы, TTL буфера, скрывать по умолчанию, старт в трее, исключать похожие символы, энтропия). Сохраняется в `settings.json`.
- **Fun** — шутка: текст про «вирус» и TON-адрес `UQAF9v0sQRrfde0MBH1SMQ9VJYNvi9R5yf5DXEgAkJYd0X6v`, **без** открытия браузера; адрес можно выделить мышью и скопировать (клик — копирует). Никаких переходов по ссылкам.
- **Трей**: ЛКМ — показать/скрыть окно; ПКМ — меню: Generate & Copy, Show, Settings…, Tools…, Exit.
- **Глобальный хоткей** `Ctrl+Alt+P` — показать окно, сгенерировать, скопировать.
- **Старт**: если `StartMinimized` — только иконка в трее.
- **DPI**: Per-Monitor V2, окно не размывается.
- **Захват экрана**: `SetWindowDisplayAffinity(WDA_EXCLUDEFROMCAPTURE)`, graceful fallback.

## 4. API

### internal/core

```go
func Generate(p Policy) (string, error)         // гарантия по одному символу каждого включённого класса
func EntropyBits(p Policy) float64              // log2(число допустимых паролей)
func CrackTimeSeconds(bits float64) float64     // 10^12 попыток/с
type PassphrasePolicy struct{ Words int; Separator string; Capitalize bool; AddDigit bool }
func Passphrase(pp PassphrasePolicy) (string, error)   // EFF large wordlist, 7776 слов
func PIN(length int) (string, error)                    // без 0000/1234/повторов
var Presets []Preset                                     // NIST, Windows AD, PCI DSS, Legacy
func ApplyPreset(p Preset) Policy
```

### internal/win32

```go
func CopyToClipboard(text string) error
func ReadClipboard() (string, bool)
func ClearClipboardIfEquals(text string)
func ExcludeFromCapture(hwnd uintptr) bool
func EnablePerMonitorDPI() error
func RegisterGlobalHotkey(hwnd uintptr, id int, mods uint32, vk uint32) error
func UnregisterGlobalHotkey(hwnd uintptr, id int) error
```

### internal/pkcert

```go
func SelfSignedCert(opts CertOptions) (certPEM, keyPEM []byte, err error) // Ed25519 и ECDSA P-256
type CertOptions struct{ CommonName string; Organization string; Days int; Algorithm string; DNSNames []string }
func MLKEMKeyPair() (decapsulationPEM, encapsulationPEM []byte, err error) // FIPS 203 ML-KEM-768
func WriteKeyPair(dir string, certPEM, keyPEM []byte) (certPath, keyPath string, err error)
```

### internal/cli

```go
func Run(args []string, stdout io.Writer) int   // 0 — успех, 2 — ошибка ввода
```
Флаги: `--length`, `--classes upper,lower,digits,special`, `--special`, `--count`, `--passphrase`,
`--words`, `--pin`, `--json`, `--entropy`, `--cert`, `--cert-cn`, `--cert-days`, `--pq`, `--out`.

### internal/ui

```go
type App struct{ /* ... */ }
func NewApp(cfg *config.Settings) (*App, error)
func (a *App) Run() error                 // блокирующий цикл
func (a *App) Show()                      // показать из трея
func (a *App) Hide()
func (a *App) GenerateAndCopy()           // для трея и хоткея
func (a *App) CurrentPassword() string
```

## 5. Приоритеты

- **P0** — окно с точной геометрией, Generate/Copy, слайдер, чекбоксы, темы, перетаскивание, трей, Ctrl+G/Ctrl+C/Esc, Ctrl+Alt+P, средняя кнопка, автоочистка буфера, сохранение настроек, CLI, тесты core.
- **P1** — passphrase/PIN/пресеты/энтропия в настройках, скрытие по умолчанию, Fun-окно.
- **P2** — Tools: сертификаты и ML-KEM.

## 6. Тесты (обязательны для core и config)

- длина всегда равна запрошенной; каждый включённый класс присутствует;
- исключённые похожие символы отсутствуют;
- алфавит — подмножество разрешённого;
- passphrase: 6 слов, разделитель, первая буква заглавная при `Capitalize`;
- энтропия: 12 символов × (26+26+10) ≈ 65.4 бит ± 0.1;
- PIN: запрет `0000`, `1234`;
- config: save/load round-trip, битый JSON → дефолты.
