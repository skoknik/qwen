// Package shahid — экстрактор Shahid (MBC) shahid.mbc.net (1-to-1 аналог yt_dlp/extractor/shahid.py).
package shahid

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

func (e *Extractor) Name() string { return "shahid" }

func (e *Extractor) Domains() []string {
	return []string{"shahid.mbc.net"}
}

var reShahidID = regexp.MustCompile(`/(?:en|ar)/(?:movies|series|shows|episodes)/[^/?#]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reShahidID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reShahidID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Shahid из %s", u)
	}
	apiURL := "https://api2.shahid.net/proxy/v2.1/playout/new/url/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Shahid API: %w", err)
	}
	return ParsePlayoutJSON(raw, m[1], u.String())
}

type shahidPlayout struct {
	Playout struct {
		URL      string  `json:"url"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Poster   string  `json:"poster"`
	} `json:"playout"`
}

// ParsePlayoutJSON разбирает JSON playout Shahid.
func ParsePlayoutJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p shahidPlayout
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Shahid: %w", err)
	}
	if p.Playout.URL == "" {
		return nil, fmt.Errorf("поток Shahid %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      p.Playout.Title,
		Duration:   p.Playout.Duration,
		Thumbnail:  p.Playout.Poster,
		Uploader:   "MBC Shahid",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "shahid",
		Formats: []model.Format{{
			ID: "hls", URL: p.Playout.URL, ManifestURL: p.Playout.URL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
