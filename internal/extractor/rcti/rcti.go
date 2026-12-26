// Package rcti — экстрактор RCTI+ (Индонезия) rctiplus.com (1-to-1 аналог yt_dlp/extractor/rcti.py).
package rcti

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

func (e *Extractor) Name() string { return "rcti" }

func (e *Extractor) Domains() []string {
	return []string{"rctiplus.com", "www.rctiplus.com", "m.rctiplus.com"}
}

var reRCTIPath = regexp.MustCompile(`/programs/\d+/[^/]+/(?:episode|clip|extra)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRCTIPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "rcti"
	if m := reRCTIPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.rctiplus.com/api/v1/video/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RCTI: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type rctiVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные RCTI+.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v rctiVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON RCTI: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("потоки RCTI %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "RCTI+ " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rcti",
		Formats: []model.Format{
			{
				ID:       "rcti-hls",
				URL:      v.HLSURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}
