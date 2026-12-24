# godl 🐹

Лёгкий загрузчик видео в духе [yt-dlp](https://github.com/yt-dlp/yt-dlp), написанный на **Go** (без внешних зависимостей!).

## Возможности
- ✅ YouTube: извлечение `ytInitialPlayerResponse` со страницы watch
- ✅ Прямые ссылки на видеофайлы (.mp4, .webm, .mkv, .m4a)
- ✅ Список форматов (`-F`)
- ✅ Скачивание лучшего формата с прогресс-баром и скоростью
- ✅ Один статический бинарник — не нужен Python и зависимости

## Сборка
```bash
go build -o godl .
```

## Использование
```bash
./godl https://www.youtube.com/watch?v=VIDEO_ID      # скачать лучшее
./godl -F https://youtu.be/VIDEO_ID                  # показать форматы
./godl -i https://youtu.be/VIDEO_ID                  # только инфо
./godl -o my_video.mp4 <URL>                         # своё имя файла
./godl https://example.com/video.mp4                 # прямая ссылка
```

## Архитектура (как у yt-dlp, но проще)
1. **Извлечение** — парсим HTML страницы, достаём JSON player response
2. **Разбор форматов** — `formats` + `adaptiveFormats` → единый список
3. **Выбор** — скоринг: видео+аudio > разрешение
4. **Скачивание** — стримим тело ответа на диск с прогрессом

## Ограничения (пока!)
- Только YouTube и прямые ссылки (yt-dlp поддерживает тысячи сайтов)
- Нет signature deciphering для защищённых URL (для обычных видео работает)
- Нет объединения видео+аудио дорожек через ffmpeg (`-f bestvideo+bestaudio`)

Хочешь добавить новый сайт? Пишем «экстрактор» — функцию, возвращающую `*VideoInfo`, как `getYouTubeInfo`.
