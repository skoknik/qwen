// Package nebula — экстрактор Nebula.tv (1-to-1 аналог yt_dlp/extractor/nebula.py).
package nebula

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

func (e *Extractor) Name() string { return "nebula" }

func (e *Extractor) Domains() []string {
	return []string{"nebula.tv", "nebula.app"}
}

var reSlug = regexp.MustCompile(`^/videos/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("некорректный URL Nebula: %s", u)
	}
	slug := m[1]
	metaURL := "https://content.api.nebula.app/content/videos/" + slug + "/"
	raw, err := opts.Client.GetContext(ctx, metaURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Nebula API: %w", err)
	}
	return ParseVideoAPI(raw, slug, u.String())
}

type nebulaVideo struct {
	ID           string  `json:"id"`
	Slug         string  `json:"slug"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Duration     float64 `json:"duration"`
	ChannelTitle string  `json:"channel_title"`
	StreamURL    string  `json:"manifest"`
	Images       struct {
		Thumbnail struct {
			Src string `json:"src"`
		} `json:"thumbnail"`
	} `json:"images"`
}

// ParseVideoAPI разбирает JSON content.api.nebula.app/content/videos/{slug}/.
func ParseVideoAPI(data []byte, fallbackSlug, pageURL string) (*model.VideoInfo, error) {
	var nv nebulaVideo
	if err := json.Unmarshal(data, &nv); err != nil {
		return nil, fmt.Errorf("разбор JSON Nebula: %w", err)
	}
	if nv.StreamURL == "" {
		return nil, fmt.Errorf("HLS-манифест Nebula %s недоступен (для платного контента передайте --cookies)", fallbackSlug)
	}
	id := nv.ID
	if id == "" {
		id = fallbackSlug
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       nv.Title,
		Description: nv.Description,
		Duration:    nv.Duration,
		Uploader:    nv.ChannelTitle,
		Thumbnail:   nv.Images.Thumbnail.Src,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nebula",
		Formats: []model.Format{{
			ID:          "hls",
			URL:         nv.StreamURL,
			ManifestURL: nv.StreamURL,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10800,
			Label:       "HLS",
		}},
	}, nil
}
