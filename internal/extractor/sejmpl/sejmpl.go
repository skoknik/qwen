// Package sejmpl — экстрактор Sejm RP (Парламент Польши) sejm.gov.pl (1-to-1 аналог yt_dlp/extractor/sejmpl.py).
package sejmpl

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

func (e *Extractor) Name() string { return "sejmpl" }

func (e *Extractor) Domains() []string {
	return []string{"sejm.gov.pl", "www.sejm.gov.pl"}
}

var reSejmPath = regexp.MustCompile(`/Sejm\d+\.nsf/transmisje(?:_arch)?\.xsp`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSejmPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Fragment
	if id == "" {
		id = u.Query().Get("unid")
	}
	if id == "" {
		id = "sejmpl"
	}
	apiURL := fmt.Sprintf("https://www.sejm.gov.pl/api/transmisje/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("SejmPL: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type sejmVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON-трансляцию Sejm RP.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v sejmVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON SejmPL: %w", err)
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("потоки SejmPL %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Sejm RP " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sejmpl",
		Formats: []model.Format{
			{
				ID:       "sejm-hls",
				URL:      v.StreamURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}
