// Package tennistv — экстрактор Tennis TV tennistv.com (1-to-1 аналог yt_dlp/extractor/tennistv.py).
package tennistv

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

func (e *Extractor) Name() string { return "tennistv" }

func (e *Extractor) Domains() []string {
	return []string{"tennistv.com", "www.tennistv.com"}
}

var reTennisTVID = regexp.MustCompile(`/videos/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTennisTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTennisTVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Tennis TV из %s", u)
	}
	apiURL := "https://www.tennistv.com/api/v1/videos/" + url.PathEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Tennis TV API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type tennisVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео Tennis TV.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v tennisVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Tennis TV: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток Tennis TV %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		Uploader:    "Tennis TV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tennistv",
		Formats: []model.Format{{
			ID: "hls", URL: v.HLSURL, ManifestURL: v.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
