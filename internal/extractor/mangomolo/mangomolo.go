// Package mangomolo — экстрактор Mangomolo mangomolo.com (1-to-1 аналог yt_dlp/extractor/mangomolo.py).
package mangomolo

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

func (e *Extractor) Name() string { return "mangomolo" }

func (e *Extractor) Domains() []string {
	return []string{"player.mangomolo.com", "mangomolo.com"}
}

var reMangomoloPath = regexp.MustCompile(`/v1/(?:video|live)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMangomoloPath.MatchString(u.Path) && u.Query().Get("id") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("id")
	if id == "" {
		id = "mangomolo"
	}
	apiURL := fmt.Sprintf("https://player.mangomolo.com/v1/api/stream?id=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Mangomolo: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type mangoStream struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	IsLive   bool    `json:"is_live"`
	HLSURL   string  `json:"hls_url"`
	Poster   string  `json:"poster"`
}

// ParseStreamJSON разбирает JSON-поток Mangomolo.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s mangoStream
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Mangomolo: %w", err)
	}
	if s.HLSURL == "" {
		return nil, fmt.Errorf("поток Mangomolo %s не найден", id)
	}
	title := s.Title
	if title == "" {
		title = "Mangomolo " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   s.Duration,
		Thumbnail:  s.Poster,
		IsLive:     s.IsLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "mangomolo",
		Formats: []model.Format{{
			ID:       "mangomolo-hls",
			URL:      s.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
