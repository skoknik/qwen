// Package tv4 — экстрактор TV4 Play (Швеция) tv4play.se (1-to-1 аналог yt_dlp/extractor/tv4.py).
package tv4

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

func (e *Extractor) Name() string { return "tv4" }

func (e *Extractor) Domains() []string {
	return []string{"tv4play.se", "www.tv4play.se", "tv4.se", "www.tv4.se"}
}

var reTV4ID = regexp.MustCompile(`/(?:video|klipp|program/[^/]+)/([a-f0-9]{16,}|\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTV4ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTV4ID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TV4 из %s", u)
	}
	id := m[1]
	apiURL := "https://playback2.a2d.tv/play/" + url.PathEscape(id) + "?service=tv4play&device=browser&protocol=hls"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TV4 playback API: %w", err)
	}
	return ParsePlaybackJSON(raw, id, u.String())
}

type tv4Playback struct {
	Metadata struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		SeriesTitle string  `json:"seriesTitle"`
		IsLive      bool    `json:"isLive"`
	} `json:"metadata"`
	PlaybackItem struct {
		ManifestURL string `json:"manifestUrl"`
		Type        string `json:"type"`
	} `json:"playbackItem"`
}

// ParsePlaybackJSON разбирает JSON playback2.a2d.tv для TV4 Play.
func ParsePlaybackJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var pb tv4Playback
	if err := json.Unmarshal(data, &pb); err != nil {
		return nil, fmt.Errorf("разбор JSON TV4: %w", err)
	}
	if pb.PlaybackItem.ManifestURL == "" {
		return nil, fmt.Errorf("манифест TV4 %s не найден", id)
	}
	proto := "m3u8"
	if pb.PlaybackItem.Type == "dash" {
		proto = "dash"
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       pb.Metadata.Title,
		Description: pb.Metadata.Description,
		Series:      pb.Metadata.SeriesTitle,
		Duration:    pb.Metadata.Duration,
		IsLive:      pb.Metadata.IsLive,
		Uploader:    "TV4",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tv4",
		Formats: []model.Format{{
			ID:       proto,
			URL:      pb.PlaybackItem.ManifestURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
