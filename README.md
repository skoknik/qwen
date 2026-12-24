# godl

Переписывание [yt-dlp](https://github.com/yt-dlp/yt-dlp) на Go. См. план в [ROADMAP.md](ROADMAP.md).

## Сборка

```
go build -o godl ./cmd/godl
```

## Использование

```
godl [опции] URL [URL...]

  -F            список форматов
  -I            только информация
  -f <селектор> best | worst | <format_id>   (по умолчанию best)
  -o <шаблон>   выходной файл, по умолчанию '%(title)s [%(id)s].%(ext)s'
  -j            дамп info_dict в JSON
  -q            тихий режим
  -retries N    повторы HTTP
```

Примеры:
```
./godl -F "https://www.youtube.com/watch?v=..."
./godl -f 18 -o video.mp4 "https://youtu.be/..."
./godl "https://example.com/file.mp4"        # прямая ссылка
./godl "https://some-site.com/page"          # generic: поиск <video>/og:video
```

## Поддерживаемые сайты

| Сайт      | Статус |
|-----------|--------|
| YouTube   | ✅ базовый (без signature decipher) |
| прямые ссылки на медиа | ✅ |
| произвольные страницы (`<video src>`, `og:video`) | ✅ generic fallback |
| Vimeo, Dailymotion, ... | 🚧 фаза 3 |

## Тесты

```
go test ./...
```
