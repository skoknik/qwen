// Package yandexvideo — экстрактор Яндекс Видео и Дзен (1-to-1 аналог yt_dlp/extractor/yandexvideo.py).
package yandexvideo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "yandexvideo" }

func (e *Extractor) Domains() []string {
	return []string{"yandex.ru", "ya.ru", "dzen.ru", "zen.yandex.ru"}
}

var (
	reDzenWatch = regexp.MustCompile(`/(?:video/watch|shorts|embed)/([a-zA-Z0-9_-]+)`)
	reYandexVid = regexp.MustCompile(`/video/(?:preview|touch/preview)/(\d+)`)
	reStreamURL = regexp.MustCompile(`https?://[^"'\s\\]+\.(?:m3u8|mpd)[^"'\s\\]*`)
	reOGTitle   = regexp.MustCompile(`<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDzenWatch.MatchString(u.Path) || reYandexVid.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "yandexvideo"
	if m := reDzenWatch.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	} else if m := reYandexVid.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы yandexvideo/dzen: %w", err)
	}
	return ParsePage(page, id, u.String())
}

// ParsePage извлекает HLS/DASH-потоки из HTML-страницы Дзена / Яндекс Видео.
func ParsePage(page []byte, id, pageURL string) (*model.VideoInfo, error) {
	title := "Yandex Video " + id
	if m := reOGTitle.FindSubmatch(page); m != nil {
		title = string(m[1])
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "yandexvideo",
	}
	seen := map[string]bool{}
	for _, match := range reStreamURL.FindAllSubmatch(page, 10) {
		raw := string(match[0])
		var decoded string
		if json.Unmarshal([]byte(`"`+raw+`"`), &decoded) == nil && decoded != "" {
			raw = decoded
		}
		if seen[raw] {
			continue
		}
		seen[raw] = true
		proto := "m3u8"
		if strings.Contains(raw, ".mpd") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("%s-%d", proto, len(info.Formats)),
			URL:      raw,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Яндекс Видео / Дзен %s не найдены", id)
	}
	return info, nil
}
