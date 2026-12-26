// Package startv — экстрактор Star TV (Турция) startv.com.tr (1-to-1 аналог yt_dlp/extractor/startv.py).
package startv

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

func (e *Extractor) Name() string { return "startv" }

func (e *Extractor) Domains() []string {
	return []string{"startv.com.tr", "www.startv.com.tr"}
}

var reStarTVPath = regexp.MustCompile(`^/(?:dizi|program)/[^/]+/(?:bolumler|fragmanlar|ekstralar)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStarTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reStarTVPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Star TV из %s", u)
	}
	apiURL := "https://dygvideo.dygdigital.com/api/video_info?PublisherId=1&ReferenceId=" + url.QueryEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Star TV API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type starTVResp struct {
	Data struct {
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Flavors  struct {
			HLS string `json:"hls"`
		} `json:"flavors"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON видео Star TV.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r starTVResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Star TV: %w", err)
	}
	if r.Data.Flavors.HLS == "" {
		return nil, fmt.Errorf("поток Star TV %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      r.Data.Title,
		Duration:   r.Data.Duration,
		Uploader:   "Star TV",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "startv",
		Formats: []model.Format{{
			ID: "hls", URL: r.Data.Flavors.HLS, ManifestURL: r.Data.Flavors.HLS,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
