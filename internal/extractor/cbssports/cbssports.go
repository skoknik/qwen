// Package cbssports — экстрактор CBS Sports cbssports.com (1-to-1 аналог yt_dlp/extractor/cbssports.py).
package cbssports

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

func (e *Extractor) Name() string { return "cbssports" }

func (e *Extractor) Domains() []string {
	return []string{"cbssports.com", "www.cbssports.com"}
}

var reCBSVideo = regexp.MustCompile(`/(?:[^/?#]+/)*video/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCBSVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCBSVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID CBS Sports из %s", u)
	}
	id := m[1]
	apiURL := "https://www.cbssports.com/api/v1/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CBS Sports API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type cbsResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео CBS Sports.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp cbsResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON CBS Sports: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if resp.HLSURL == "" {
		return nil, fmt.Errorf("поток CBS Sports %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumbnail,
		Uploader:    "CBS Sports",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cbssports",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
