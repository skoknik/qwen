// Package imggaming — экстрактор IMG Gaming / Endeavor Streaming OTT (1-to-1 аналог yt_dlp/extractor/imggaming.py).
package imggaming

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

func (e *Extractor) Name() string { return "imggaming" }

func (e *Extractor) Domains() []string {
	return []string{"dve-api.imggaming.com", "imggaming.com", "www.imggaming.com"}
}

var reIMGPath = regexp.MustCompile(`/(?:video|vod|live)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIMGPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "imggaming"
	if m := reIMGPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://dve-api.imggaming.com/v2/vod/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("IMGGaming: %w", err)
	}
	return ParseVODJSON(raw, id, u.String())
}

type imgVOD struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnailUrl"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVODJSON разбирает JSON-ответ IMG Gaming OTT API.
func ParseVODJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v imgVOD
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON IMGGaming: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("HLS-поток IMGGaming %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "IMG Gaming " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "imggaming",
		Formats: []model.Format{{
			ID:       "img-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
