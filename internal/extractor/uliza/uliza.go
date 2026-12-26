// Package uliza — экстрактор ULIZA uliza.jp (1-to-1 аналог yt_dlp/extractor/uliza.py).
package uliza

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

func (e *Extractor) Name() string { return "uliza" }

func (e *Extractor) Domains() []string {
	return []string{"uliza.jp", "player-api.p.uliza.jp"}
}

var reUlizaID = regexp.MustCompile(`/v1/players/([^/?#]+)|/embed/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUlizaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "uliza"
	if m := reUlizaID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://player-api.p.uliza.jp/v1/players/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("ULIZA: %w", err)
	}
	return ParsePlayerJSON(raw, id, u.String())
}

type ulizaPlayer struct {
	Title     string  `json:"title"`
	Duration  float64 `json:"duration"`
	Poster    string  `json:"poster"`
	MasterURL string  `json:"master_url"`
	HLSURL    string  `json:"hls_url"`
}

// ParsePlayerJSON разбирает JSON-конфигурацию плеера ULIZA.
func ParsePlayerJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p ulizaPlayer
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON ULIZA: %w", err)
	}
	streamURL := p.MasterURL
	if streamURL == "" {
		streamURL = p.HLSURL
	}
	if streamURL == "" {
		return nil, fmt.Errorf("поток ULIZA %s не найден", id)
	}
	title := p.Title
	if title == "" {
		title = "ULIZA " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   p.Duration,
		Thumbnail:  p.Poster,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "uliza",
		Formats: []model.Format{{
			ID:       "uliza-hls",
			URL:      streamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
