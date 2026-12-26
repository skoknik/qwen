// Package wat — экстрактор WAT.tv / TF1 wat.tv (1-to-1 аналог yt_dlp/extractor/wat.py).
package wat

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

func (e *Extractor) Name() string { return "wat" }

func (e *Extractor) Domains() []string {
	return []string{"wat.tv", "www.wat.tv"}
}

var reWatID = regexp.MustCompile(`/video/[^/?#]+-([a-zA-Z0-9]+)_|/embedframe/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWatID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "wat"
	if m := reWatID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://mediainfo.tf1.fr/mediainfocombo/%s?context=MYTF1&pver=4001000", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("WAT: %w", err)
	}
	return ParseMediaInfoJSON(raw, id, u.String())
}

type watMediaInfo struct {
	Media struct {
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Poster   string  `json:"poster"`
	} `json:"media"`
	Delivery struct {
		URL    string `json:"url"`
		Format string `json:"format"`
	} `json:"delivery"`
}

// ParseMediaInfoJSON разбирает JSON-ответ mediainfocombo WAT/TF1.
func ParseMediaInfoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var w watMediaInfo
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		return nil, fmt.Errorf("разбор JSON WAT: %w", err)
	}
	if w.Delivery.URL == "" {
		return nil, fmt.Errorf("поток WAT %s не найден", id)
	}
	ext := "m3u8"
	proto := "m3u8_native"
	if w.Delivery.Format == "dash" {
		ext = "mpd"
		proto = "http_dash_segments"
	}
	title := w.Media.Title
	if title == "" {
		title = "WAT " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   w.Media.Duration,
		Thumbnail:  w.Media.Poster,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "wat",
		Formats: []model.Format{{
			ID:       "wat-" + ext,
			URL:      w.Delivery.URL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
