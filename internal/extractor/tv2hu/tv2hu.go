// Package tv2hu — экстрактор TV2 Play (Венгрия) tv2play.hu (1-to-1 аналог yt_dlp/extractor/tv2hu.py).
package tv2hu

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

func (e *Extractor) Name() string { return "tv2hu" }

func (e *Extractor) Domains() []string {
	return []string{"tv2play.hu", "www.tv2play.hu", "tv2.hu"}
}

var reTV2HuSlug = regexp.MustCompile(`^/([^/?#]+/[^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTV2HuSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTV2HuSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь путь TV2 Play из %s", u)
	}
	apiURL := "https://tv2play.hu/api/search/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TV2 Play API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type tv2HuVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"lead"`
	Duration    float64 `json:"length"`
	ImageURL    string  `json:"imageUrl"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON видео TV2 Play (Венгрия).
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v tv2HuVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TV2 Play: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.ImageURL,
		Uploader:    "TV2 Play",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tv2hu",
	}
	if v.StreamURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: v.StreamURL, ManifestURL: v.StreamURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TV2 Play %s не найдены", id)
	}
	return info, nil
}
