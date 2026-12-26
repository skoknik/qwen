// Package agalega — экстрактор AGalega agalega.gal (1-to-1 аналог yt_dlp/extractor/agalega.py).
package agalega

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

func (e *Extractor) Name() string { return "agalega" }

func (e *Extractor) Domains() []string {
	return []string{"agalega.gal", "www.agalega.gal", "agalegaaudio.gal"}
}

var reAGalegaID = regexp.MustCompile(`/videos/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAGalegaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "agalega"
	if m := reAGalegaID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.agalega.gal/api/v1/videos/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("AGalega API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type agalegaVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео AGalega.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v agalegaVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON AGalega: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток AGalega %s не найден", id)
	}
	if v.ID != "" {
		id = v.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "agalega",
		Formats: []model.Format{{
			ID:       "agalega-hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
