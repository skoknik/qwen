// Package antenna — экстрактор ANT1 antenna.gr (1-to-1 аналог yt_dlp/extractor/antenna.py).
package antenna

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

func (e *Extractor) Name() string { return "antenna" }

func (e *Extractor) Domains() []string {
	return []string{"antenna.gr", "www.antenna.gr", "ant1news.gr"}
}

var reAntennaID = regexp.MustCompile(`/watch/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAntennaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "antenna"
	if m := reAntennaID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.antenna.gr/templates/data/player?cid=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ANT1 API: %w", err)
	}
	return ParsePlayerJSON(raw, id, u.String())
}

type antennaResp struct {
	Title    string  `json:"title"`
	Thumb    string  `json:"thumb"`
	Duration float64 `json:"duration"`
	URL      string  `json:"url"`
}

// ParsePlayerJSON разбирает JSON плеера ANT1.
func ParsePlayerJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r antennaResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON ANT1: %w", err)
	}
	if r.URL == "" {
		return nil, fmt.Errorf("поток ANT1 %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      r.Title,
		Duration:   r.Duration,
		Thumbnail:  r.Thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "antenna",
		Formats: []model.Format{{
			ID:       "ant1-hls",
			URL:      r.URL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
