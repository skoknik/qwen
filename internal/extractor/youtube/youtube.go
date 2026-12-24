// Package youtube — экстрактор YouTube (MVP фазы 1).
// Извлекает ytInitialPlayerResponse со страницы watch.
package youtube

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/extractor/youtube/innertube"
	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "youtube" }

func (e *Extractor) Domains() []string {
	return []string{"youtube.com", "youtu.be", "m.youtube.com", "music.youtube.com"}
}

var reID = regexp.MustCompile(`(?:v=|youtu\.be/|shorts/|embed/)([A-Za-z0-9_-]{11})`)

func (e *Extractor) Accept(u *url.URL) bool {
	if u.Host == "youtu.be" {
		return len(strings.Trim(u.Path, "/")) == 11
	}
	q := u.Query()
	return q.Get("v") != "" || strings.HasPrefix(u.Path, "/shorts/") || strings.HasPrefix(u.Path, "/embed/")
}

// playerResponse — упрощённая структура ytInitialPlayerResponse.
type playerResponse struct {
	VideoDetails struct {
		VideoID          string `json:"videoId"`
		Title            string `json:"title"`
		LengthSeconds    string `json:"lengthSeconds"`
		Author           string `json:"author"`
		ViewCount        string `json:"viewCount"`
		ShortDescription string `json:"shortDescription"`
	} `json:"videoDetails"`
	StreamingData struct {
		Formats         []rawFormat `json:"formats"`
		AdaptiveFormats []rawFormat `json:"adaptiveFormats"`
	} `json:"streamingData"`
	Microformat struct {
		PlayerMicroformatRenderer struct {
			Thumbnail struct{ URL string } `json:"thumbnail"`
		} `json:"playerMicroformatRenderer"`
	} `json:"microformat"`
	PlayabilityStatus struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"playabilityStatus"`
}

type rawFormat struct {
	Itag          int     `json:"itag"`
	URL           string  `json:"url"`
	MimeType      string  `json:"mimeType"`
	Fps           float64 `json:"fps"`
	Quality       string  `json:"quality"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
	ContentLength string  `json:"contentLength"`
	Bitrate       int64   `json:"bitrate"`
	HasVideo      *bool   `json:"hasVideo"`
	HasAudio      *bool   `json:"hasAudio"`
}

// innertubeFetcher адаптирует utils.Client к интерфейсу innertube.Fetcher.
type innertubeFetcher struct{ c *utils.Client }

func (f innertubeFetcher) DoWithHeaders(method, rawURL string, body io.Reader, headers map[string]string) (*http.Response, error) {
	return f.c.DoWithHeaders(method, rawURL, body, headers)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := extractVideoID(u)
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID видео из %s", u)
	}

	// Путь 1: InnerTube API с перебором клиентов (android/ios/tv/web).
	// Даёт форматы без JS-расшифровки для большинства клиентов.
	clientUsed, data, itErr := innertube.ExtractBest(innertubeFetcher{opts.Client}, id)
	if itErr == nil {
		info, err := ParsePlayerResponse(data)
		if err == nil && len(info.Formats) > 0 {
			info.URL = "https://www.youtube.com/watch?v=" + id
			info.WebpageURL = info.URL
			info.AdditionalData = map[string]any{"innertube_client": clientUsed.Name}
			return info, nil
		}
		if err != nil && !IsPlayability(err) {
			itErr = err
		}
	}

	// Путь 2: fallback — парсинг ytInitialPlayerResponse со страницы watch.
	htmlBytes, err := opts.Client.Get("https://www.youtube.com/watch?v="+id, map[string]string{
		"Cookie": "CONSENT=YES+1",
	})
	if err != nil {
		if itErr != nil {
			return nil, fmt.Errorf("innertube: %v; страница: %w", itErr, err)
		}
		return nil, err
	}
	jsonData, err := utils.ExtractJSONObject(string(htmlBytes), "ytInitialPlayerResponse")
	if err != nil {
		if itErr != nil {
			return nil, fmt.Errorf("innertube: %v; %w", itErr, err)
		}
		return nil, err
	}
	info, err := ParsePlayerResponse(jsonData)
	if err != nil {
		return nil, err
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы не найдены (требуется расшифровка подписи — подфаза decipher)")
	}
	return info, nil
}

// IsPlayability — ошибка статуса воспроизводимости (приватное/регион/бот-чек).
func IsPlayability(err error) bool {
	var pe *ErrPlayability
	return errors.As(err, &pe)
}

func extractVideoID(u *url.URL) string {
	if id := u.Query().Get("v"); len(id) == 11 {
		return id
	}
	m := reID.FindStringSubmatch(u.String())
	if m != nil {
		return m[1]
	}
	// youtu.be/<id>
	if strings.Contains(u.Host, "youtu.be") {
		p := strings.Trim(u.Path, "/")
		if len(p) >= 11 {
			return p[:11]
		}
	}
	return ""
}

func codecsFromMime(mime string) string {
	if i := strings.Index(mime, `codecs="`); i >= 0 {
		rest := mime[i+8:]
		if j := strings.Index(rest, `"`); j >= 0 {
			return rest[:j]
		}
	}
	return ""
}

func firstCodec(codecs string) string {
	parts := strings.Split(codecs, ",")
	if len(parts) == 0 {
		return "unknown"
	}
	c := strings.TrimSpace(parts[0])
	if strings.HasPrefix(c, "avc") {
		return "h264"
	}
	return c
}

func audioCodec(codecs string) string {
	for _, p := range strings.Split(codecs, ",") {
		c := strings.TrimSpace(p)
		if strings.HasPrefix(c, "mp4a") {
			return "aac"
		}
		if strings.HasPrefix(c, "opus") {
			return "opus"
		}
	}
	return "unknown"
}

// qualityScore — упрощённый аналог _get_quality_sort из yt-dlp.
func qualityScore(f model.Format) int {
	score := 0
	if f.HasVideo {
		score += 10000
		score += f.Height
	} else {
		score -= 1000 // аудио отдельно — ниже видео-форматов
	}
	if f.HasAudio {
		score += 100
	}
	if !f.IsAdaptive {
		score += 50 // прогрессивные предпочтительнее для одиночного скачивания
	}
	switch f.Ext {
	case "mp4":
		score += 5
	case "webm":
		score += 3
	}
	return score
}

func formatLabel(f model.Format) string {
	if !f.HasVideo {
		return "audio only (" + f.ACodec + ")"
	}
	h := strconv.Itoa(f.Height)
	if f.FPS > 0 {
		h += fmt.Sprintf("@%.0f", f.FPS)
	}
	return h + "p " + f.VCodec + "+" + f.ACodec
}
