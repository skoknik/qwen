// Package nexx — экстрактор nexx.cloud / nexxOMNIA (видеоинфраструктура DACH) (1-to-1 аналог yt_dlp/extractor/nexx.py).
package nexx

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

func (e *Extractor) Name() string { return "nexx" }

func (e *Extractor) Domains() []string {
	return []string{"embed.nexx.cloud", "api.nexx.cloud", "nexx.cloud"}
}

var reNexxPath = regexp.MustCompile(`/(\d+)/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNexxPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	domainID := "747"
	id := "nexx"
	if m := reNexxPath.FindStringSubmatch(u.Path); m != nil {
		domainID = m[1]
		id = m[2]
	}
	apiURL := fmt.Sprintf("https://api.nexx.cloud/v3/%s/videos/byid/%s", domainID, id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("nexx: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type nexxResp struct {
	Result struct {
		General struct {
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Duration    float64 `json:"runtime"`
		} `json:"general"`
		ImageData struct {
			Thumb string `json:"thumb"`
		} `json:"imagedata"`
		StreamData struct {
			CDNShield string `json:"cdnShieldHTTP"`
			HLS       string `json:"hls"`
		} `json:"streamdata"`
	} `json:"result"`
}

// ParseVideoJSON разбирает JSON-ответ API nexx.cloud.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r nexxResp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON nexx: %w", err)
	}
	streamURL := r.Result.StreamData.HLS
	if streamURL == "" {
		streamURL = r.Result.StreamData.CDNShield
	}
	if streamURL == "" {
		return nil, fmt.Errorf("поток nexx %s не найден", id)
	}
	title := r.Result.General.Title
	if title == "" {
		title = "nexx " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: r.Result.General.Description,
		Duration:    r.Result.General.Duration,
		Thumbnail:   r.Result.ImageData.Thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nexx",
		Formats: []model.Format{{
			ID:       "nexx-hls",
			URL:      streamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
