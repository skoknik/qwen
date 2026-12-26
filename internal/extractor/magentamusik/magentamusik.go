// Package magentamusik — экстрактор MagentaMusik (Германия, фестивали и концерты) magentamusik.de (1-to-1 аналог yt_dlp/extractor/magentamusik.py).
package magentamusik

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

func (e *Extractor) Name() string { return "magentamusik" }

func (e *Extractor) Domains() []string {
	return []string{"magentamusik.de", "www.magentamusik.de"}
}

var reMagentaPath = regexp.MustCompile(`/([a-zA-Z0-9_-]+-\d{4}-vod|[0-9]{10,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMagentaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "magentamusik"
	if m := reMagentaPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://wcps.t-online.de/cvss/magentamusik/vodplayer/v3/player/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MagentaMusik: %w", err)
	}
	return ParsePlayerJSON(raw, id, u.String())
}

type magentaPlayer struct {
	Content struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Image       string  `json:"image"`
		StreamURL   string  `json:"hlsUrl"`
	} `json:"content"`
}

// ParsePlayerJSON разбирает JSON-конфигурацию концертного VOD MagentaMusik.
func ParsePlayerJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p magentaPlayer
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON MagentaMusik: %w", err)
	}
	if p.Content.StreamURL == "" {
		return nil, fmt.Errorf("поток MagentaMusik %s не найден", id)
	}
	title := p.Content.Title
	if title == "" {
		title = "MagentaMusik " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: p.Content.Description,
		Duration:    p.Content.Duration,
		Thumbnail:   p.Content.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "magentamusik",
		Formats: []model.Format{{
			ID:       "magenta-hls",
			URL:      p.Content.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
