// Package kinopoisk — экстрактор Кинопоиск kinopoisk.ru (1-to-1 аналог yt_dlp/extractor/kinopoisk.py).
package kinopoisk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "kinopoisk" }

func (e *Extractor) Domains() []string {
	return []string{"kinopoisk.ru", "hd.kinopoisk.ru"}
}

var (
	reKPFilm     = regexp.MustCompile(`/(?:film|series)/(\d+)`)
	reNextData   = regexp.MustCompile(`(?s)<script[^>]+id=["']__NEXT_DATA__["'][^>]*>(.*?)</script>`)
	reStreamJSON = regexp.MustCompile(`https?://[^"'\s\\]+\.(?:m3u8|mpd)[^"'\s\\]*`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKPFilm.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reKPFilm.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Кинопоиска из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы kinopoisk.ru: %w", err)
	}
	return ParsePage(page, id, u.String())
}

// ParsePage извлекает метаданные и потоки трейлера/видео из HTML/JSON Кинопоиска.
func ParsePage(page []byte, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		Title:      "Kinopoisk " + id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "kinopoisk",
	}
	if nd := reNextData.FindSubmatch(page); nd != nil {
		var root map[string]any
		if json.Unmarshal(nd[1], &root) == nil {
			extractTitleAndStreams(root, info)
		}
	}
	if len(info.Formats) == 0 {
		for i, match := range reStreamJSON.FindAllSubmatch(page, 4) {
			link := string(match[0])
			proto := "m3u8"
			if regexp.MustCompile(`\.mpd`).MatchString(link) {
				proto = "dash"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("%s-%d", proto, i),
				URL:      link,
				Ext:      "mp4",
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки kinopoisk.ru %s не найдены", id)
	}
	return info, nil
}

func extractTitleAndStreams(v any, info *model.VideoInfo) {
	switch cur := v.(type) {
	case map[string]any:
		if t, ok := cur["title"].(string); ok && t != "" && info.Title == "Kinopoisk "+info.ID {
			info.Title = t
		}
		if u, ok := cur["streamUrl"].(string); ok && u != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("stream-%d", len(info.Formats)),
				URL:      u,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
		for _, child := range cur {
			extractTitleAndStreams(child, info)
		}
	case []any:
		for _, item := range cur {
			extractTitleAndStreams(item, info)
		}
	}
}
