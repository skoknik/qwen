// Package prankcast — экстрактор PrankCast prankcast.com (1-to-1 аналог yt_dlp/extractor/prankcast.py).
package prankcast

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

func (e *Extractor) Name() string { return "prankcast" }

func (e *Extractor) Domains() []string {
	return []string{"prankcast.com", "www.prankcast.com"}
}

var (
	rePrankCastPath = regexp.MustCompile(`/[^/]+/(?:showreel|soundboard)/(\d+)`)
	rePrankCastJSON = regexp.MustCompile(`(?s)ssr_data\s*=\s*(\{.*?\});`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePrankCastPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "prankcast"
	if m := rePrankCastPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PrankCast: %w", err)
	}
	if m := rePrankCastJSON.FindStringSubmatch(body); m != nil {
		return ParseSSRJSON(m[1], id, u.String())
	}
	return ParseSSRJSON(body, id, u.String())
}

type prankcastData struct {
	Title       string  `json:"broadcast_title"`
	Description string  `json:"broadcast_description"`
	UserName    string  `json:"user_name"`
	Recording   string  `json:"recording_url"`
	Duration    float64 `json:"duration"`
}

// ParseSSRJSON разбирает SSR JSON аудиозаписи PrankCast.
func ParseSSRJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var d prankcastData
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		return nil, fmt.Errorf("разбор JSON PrankCast: %w", err)
	}
	if strings.TrimSpace(d.Recording) == "" {
		return nil, fmt.Errorf("аудиозапись PrankCast %s не найдена", id)
	}
	title := strings.TrimSpace(d.Title)
	if title == "" {
		title = "PrankCast " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: d.Description,
		Uploader:    d.UserName,
		Duration:    d.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "prankcast",
		Formats: []model.Format{{
			ID:       "prankcast-mp3",
			URL:      d.Recording,
			Ext:      "mp3",
			Protocol: "https",
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}
