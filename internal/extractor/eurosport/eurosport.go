// Package eurosport — экстрактор Eurosport eurosport.com (1-to-1 аналог yt_dlp/extractor/eurosport.py).
package eurosport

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

func (e *Extractor) Name() string { return "eurosport" }

func (e *Extractor) Domains() []string {
	return []string{"eurosport.com", "www.eurosport.com", "eurosport.fr", "eurosport.de", "eurosport.it"}
}

var reEurosportID = regexp.MustCompile(`_vid(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEurosportID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reEurosportID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Eurosport из %s", u)
	}
	id := m[1]
	apiURL := "https://netsport.eurosport.io/v1/videos/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Eurosport API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type eurosportVideo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	HLSURL      string `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON Eurosport video API.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v eurosportVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Eurosport: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток Eurosport %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    float64(v.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "eurosport",
		Formats: []model.Format{{
			ID:       "eurosport-hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
