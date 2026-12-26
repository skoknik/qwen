// Package telequebec — экстрактор Télé-Québec telequebec.tv (1-to-1 аналог yt_dlp/extractor/telequebec.py).
package telequebec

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

func (e *Extractor) Name() string { return "telequebec" }

func (e *Extractor) Domains() []string {
	return []string{"telequebec.tv", "www.telequebec.tv", "video.telequebec.tv"}
}

var reTQID = regexp.MustCompile(`/(?:emission|films|documentaires|media)/[^/?#]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTQID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTQID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Télé-Québec из %s", u)
	}
	apiURL := "https://mnmedias.api.telequebec.tv/api/v4/player/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Télé-Québec API: %w", err)
	}
	return ParsePlayerJSON(raw, m[1], u.String())
}

type tqPlayer struct {
	Data struct {
		Product struct {
			Title       string  `json:"titre"`
			Description string  `json:"description"`
			Duration    float64 `json:"duree"`
			StreamURL   string  `json:"streamUrl"`
		} `json:"product"`
	} `json:"data"`
}

// ParsePlayerJSON разбирает JSON mnmedias.api.telequebec.tv.
func ParsePlayerJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p tqPlayer
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Télé-Québec: %w", err)
	}
	pr := p.Data.Product
	if pr.StreamURL == "" {
		return nil, fmt.Errorf("поток Télé-Québec %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       pr.Title,
		Description: pr.Description,
		Duration:    pr.Duration,
		Uploader:    "Télé-Québec",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "telequebec",
		Formats: []model.Format{{
			ID: "hls", URL: pr.StreamURL, ManifestURL: pr.StreamURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
