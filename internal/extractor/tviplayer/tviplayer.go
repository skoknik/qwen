// Package tviplayer — экстрактор TVI Player (Португалия) tviplayer.iol.pt (1-to-1 аналог yt_dlp/extractor/tviplayer.py).
package tviplayer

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

func (e *Extractor) Name() string { return "tviplayer" }

func (e *Extractor) Domains() []string {
	return []string{"tviplayer.iol.pt"}
}

var reTVIPath = regexp.MustCompile(`/programa/[^/]+/[a-f0-9]+/video/([a-f0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTVIPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "tviplayer"
	if m := reTVIPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TVIPlayer: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reTVIConfig = regexp.MustCompile(`(?s)jsonData\s*=\s*(\{.*?\});`)

type tviConfig struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Cover       string  `json:"cover"`
	VideoURL    string  `json:"videoUrl"`
}

// ParsePageHTML разбирает jsonData страницы TVI Player.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reTVIConfig.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("конфигурация TVIPlayer %s не найдена", id)
	}
	var cfg tviConfig
	if err := json.Unmarshal([]byte(m[1]), &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON TVIPlayer: %w", err)
	}
	if cfg.VideoURL == "" {
		return nil, fmt.Errorf("поток TVIPlayer %s не найден", id)
	}
	title := cfg.Title
	if title == "" {
		title = "TVI Player " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: cfg.Description,
		Duration:    cfg.Duration,
		Thumbnail:   cfg.Cover,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tviplayer",
		Formats: []model.Format{{
			ID:       "tvi-hls",
			URL:      cfg.VideoURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
