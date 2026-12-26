// Детектор типичных ошибок ввода URL (1-to-1 аналог yt_dlp/extractor/commonmistakes.py).
package extractor

import (
	"fmt"
	"strings"
)

// CheckCommonMistake проверяет URL на частые опечатки пользователей (как CommonMistakesIE в yt-dlp)
// и возвращает понятную подсказку, если ввод явно ошибочный.
func CheckCommonMistake(raw string) error {
	s := strings.TrimSpace(strings.ToLower(raw))
	switch s {
	case "", "url", "video", "youtube", "http://", "https://":
		return fmt.Errorf("передан некорректный URL %q — укажите полную ссылку на видео (например https://youtu.be/...)", raw)
	case "youtube.com/watch", "www.youtube.com/watch", "https://www.youtube.com/watch", "https://youtube.com/watch":
		return fmt.Errorf("URL %q не содержит параметр ?v=<VIDEO_ID> (возможно, в shell не экранирован символ '&')", raw)
	}
	if strings.HasPrefix(s, "file://") {
		return fmt.Errorf("локальные file:// URL не поддерживаются загрузчиком: %s", raw)
	}
	return nil
}
