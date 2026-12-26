// Package generic — экстрактор произвольных страниц: ищет og:video, <video src>,
// <source src>, JSON-LD VideoObject и ссылки на .m3u8. Аналог GenericIE из yt-dlp.
package generic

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

type Extractor struct{}

func (e *Extractor) Name() string         { return "generic" }
func (e *Extractor) Domains() []string    { return nil }
func (e *Extractor) Accept(*url.URL) bool { return false }

var (
	reVideoSrc  = regexp.MustCompile(`(?i)<video[^>]+src=["']([^"']+)["']`)
	reSourceSrc = regexp.MustCompile(`(?i)<source[^>]+src=["']([^"']+)["']`)
	reOgVideo   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:video(?::url|_secure)?["'][^>]+content=["']([^"']+)["']`)
	reM3U8      = regexp.MustCompile(`https?://[^\s"'<>]+\.m3u8(?:\?[^\s"'<>]*)?`)
	reJSONLD    = regexp.MustCompile(`(?is)<script[^>]+type=["']application/ld\+json["'][^>]*>([\s\S]*?)</script>`)
	reTitle     = regexp.MustCompile(`(?i)<title[^>]*>([^<]+)</title>`)
	mediaExts   = []string{".mp4", ".webm", ".mkv", ".m4a", ".mp3", ".ogg", ".opus", ".mov", ".m3u8"}
)

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	return e.ExtractAny(ctx, u.String(), opts)
}

// ExtractAny скачивает произвольную HTML-страницу и ищет на ней встроенное видео/аудио.
func (e *Extractor) ExtractAny(ctx context.Context, webpage string, opts *extractor.Options) (*model.VideoInfo, error) {
	htmlBytes, err := opts.Client.GetContext(ctx, webpage, nil)
	if err != nil {
		return nil, err
	}
	return ParseHTML(string(htmlBytes), webpage)
}

// ParseHTML выделяет медиа-ссылки и заголовок из HTML без сетевых вызовов (удобно для тестов).
func ParseHTML(html, webpage string) (*model.VideoInfo, error) {
	base, err := url.Parse(webpage)
	if err != nil {
		return nil, err
	}

	title := base.Host
	if m := reTitle.FindStringSubmatch(html); m != nil {
		title = strings.TrimSpace(m[1])
	}

	seen := map[string]bool{}
	var formats []model.Format
	addMedia := func(raw, label string, priority int) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		ref, err := url.Parse(raw)
		if err != nil {
			return
		}
		abs := base.ResolveReference(ref)
		uStr := abs.String()
		if seen[uStr] {
			return
		}
		seen[uStr] = true

		ext := "mp4"
		proto := abs.Scheme
		low := strings.ToLower(abs.Path)
		for _, me := range mediaExts {
			if strings.HasSuffix(low, me) {
				ext = strings.TrimPrefix(me, ".")
				break
			}
		}
		if ext == "m3u8" {
			proto = "m3u8"
			ext = "mp4"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("generic-%d", len(formats)+1),
			URL:      uStr,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + priority,
			Label:    label,
		})
	}

	// 1. JSON-LD VideoObject
	for _, m := range reJSONLD.FindAllStringSubmatch(html, -1) {
		var ld struct {
			Type       string `json:"@type"`
			Name       string `json:"name"`
			ContentURL string `json:"contentUrl"`
		}
		if json.Unmarshal([]byte(strings.TrimSpace(m[1])), &ld) == nil && ld.ContentURL != "" {
			if ld.Name != "" {
				title = ld.Name
			}
			addMedia(ld.ContentURL, "json-ld VideoObject", 300)
		}
	}
	// 2. og:video
	if m := reOgVideo.FindStringSubmatch(html); m != nil {
		addMedia(m[1], "og:video", 200)
	}
	// 3. <video src> и <source src>
	for _, m := range reVideoSrc.FindAllStringSubmatch(html, -1) {
		addMedia(m[1], "html5 <video>", 150)
	}
	for _, m := range reSourceSrc.FindAllStringSubmatch(html, -1) {
		addMedia(m[1], "html5 <source>", 140)
	}
	// 4. Прямые .m3u8 URL в скриптах
	for _, m := range reM3U8.FindAllString(html, 5) {
		addMedia(m, "embedded HLS", 100)
	}

	if len(formats) == 0 {
		return nil, fmt.Errorf("медиа не найдено на странице (нет VideoObject, og:video, <video> или .m3u8)")
	}

	return &model.VideoInfo{
		ID:         base.Host + base.Path,
		Title:      title,
		URL:        webpage,
		WebpageURL: webpage,
		Extractor:  "generic",
		Formats:    formats,
	}, nil
}
