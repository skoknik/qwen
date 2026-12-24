# godl — план переписывания yt-dlp на Go

## Реалистичная оценка объёма

yt-dlp ≈ 600 тыс. строк Python, ~1800 извлекающих сайтов (extractor'ов).
Полная копия нереалистична и не нужна. Стратегия: **ядро + самые популярные сайты**.
Каждый этап — самостоятельный релиз с рабочим CLI.

## Архитектура

```
godl/
├── cmd/godl/main.go          # точка входа
├── internal/
│   ├── model/                # VideoInfo, Format, SubsetInfo
│   ├── utils/                # HTTP-клиент, логгер, парсинг HTML/JS-объектов
│   ├── downloader/           # скачивание, прогресс, повторные попытки, resume
│   ├── selector/             # формат-селектор (-f "bestvideo+bestaudio", "18", ...)
│   ├── postprocess/          # ffmpeg: склейка, извлечение аудио, конвертация
│   ├── cli/                  # флаги, конфиг-файлы, вывод
│   └── extractor/            # реестр экстракторов
│       ├── registry.go       # интерфейс Extractor + маппинг доменов
│       ├── youtube/          # #1 приоритет
│       ├── vimeo/            # #2
│       ├── dailymotion/      # #3
│       ├── soundcloud/       # #4
│       ├── twitter/          # #5
│       └── ...               # дальше по списку популярности
```

Ключевой интерфейс (аналог InfoExtractor):

```go
type Extractor interface {
    Name() string
    Domains() []string                 // для матчинга URL
    Accept(u *url.URL) bool
    Extract(ctx context.Context, u *url.URL, opts Options) (*model.VideoInfo, error)
}
```

## Этапы

### Фаза 0 — Каркас (1-2 сессии) ✅ начато
- [x] Структура модулей (internal/*)
- [x] `model`: VideoInfo / Format со всеми полями (itag, ext, protocol, vcodec...)
- [x] `utils`: HTTP-клиент с ретраями, User-Agent, куки; поиск подстрок (`ytInitialPlayerResponse = {...};`)
- [x] `extractor/registry`: регистрация + матч по домену
- [x] `cli`: разбор аргументов (spf13/cobra или stdlib flag), `--version`, `-h`
- [x] `downloader`: GET со стримингом, прогресс-бар, `.part` файл, resume (Range)

### Фаза 1 — YouTube MVP (3-5 сессий)
- [x] Парсинг watch-страницы → player response (JSON)
- [x] Форматы: adaptive/dash, itag-таблица, выбор best (упрощённый quality score)
- [ ] Извлечение подписей (signature decipher) — самый сложный кусок:
      нужно исполнять JS-функции из player-скрипта. Варианты:
      a) `dop251/goja` (JS-движок на Go) — медленно, но надёжно
      b) порт алгоритма descrambler (как NewPipe) — быстро, требует поддержки версий плеера
- [ ] Нелицензионные/подростковые видео: client fallback (android/ios/tv)
- [ ] Плейлисты (`&list=`), пагинация через InnerTube API
- [ ] `-f` селектор: `best`, `worst`, `bv+ba`, `18`, `/mp4`, фильтры (`[height<=720]`)

### Фаза 2 — Ядро качества жизни (2-4 сессии)
- [ ] `postprocess`: обёртка над ffmpeg (merge webm+m4a → mp4, `-x` извлечение mp3)
- [ ] Куки: `--cookies-from-browser` (chromium/sqlite, firefox) и `--cookies file.txt`
- [ ] `-o` шаблоны выходных имён (`%(title)s.%(ext)s`)
- [ ] Массовое скачивание: список URL, `--batch-file`, rate limit
- [ ] Тесты: golden JSON-ответы, интеграционные тесты на моках

### Фаза 3 — Топ сайты (по 1-2 сессии на сайт)
- [ ] Vimeo (открытый API)
- [ ] Dailymotion
- [ ] SoundCloud
- [ ] Twitter/X (GraphQL API)
- [ ] TikTok
- [ ] Reddit
- [ ] Twitch (VOD/clips)
- [ ] Instagram, Facebook
- [ ] Яндекс.Диск / Rutube (для RU-аудитории)

### Фаза 4 — Расширенные фичи (по мере надобности)
- [ ] Прокси, `--forks` (многопоточные сегменты), HLS/DASH манифесты (m3u8)
- [ ] Subtitles, thumbnails, metadata (ID3)
- [ ] Архив (`--download-archive`), плагины, `--js-runtimes`
- [ ] Генератор man-страницы / shell completion

## Методика работы
1. Одна сессия = одна закрытая задача из чек-листа + рабочий бинарник.
2. Каждый экстрактор пишем по исходнику Python-версии (`yt_dlp/extractor/<name>.py`).
3. Регрессия: держим таблицу тестовых URL, гоняем после каждой фазы.
4. Решения по спорным местам (goja vs порт descrambler) принимаем в начале фазы.

**Фаза 0 завершена (2025-12-24).** Структура: cmd/godl, internal/{model,utils,downloader,extractor,youtube,cli}. Старый monolithic main.go удалён. unit-тесты на utils и registry проходят.

**Следующий шаг:** Фаза 1 — полноценный селектор `-f` (`bv+ba`, `[height<=720]`), signature decipher (goja или порт descrambler), плейлисты через InnerTube.
