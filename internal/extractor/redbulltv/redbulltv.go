// Package redbulltv — экстрактор Red Bull TV redbull.com (1-to-1 аналог yt_dlp/extractor/redbulltv.py).
package redbulltv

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

func (e *Extractor) Name() string { return "redbulltv" }

func (e *Extractor) Domains() []string {
	return []string{"redbull.com", "www.redbull.com", "redbull.tv", "www.redbull.tv"}
}

var reRBID = regexp.MustCompile(`/(?:video|live|episode|film)/(?:[^/?#]+/)?(rrn:content:[^/?#]+|AP-[A-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRBID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRBID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Red Bull TV из %s", u)
	}
	id := m[1]
	apiURL := "https://api.redbull.tv/v3/products/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Red Bull TV API: %w", err)
	}
	return ParseProductJSON(raw, id, u.String())
}

type rbResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"long_description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"image_url"`
	VideoURL    string  `json:"video_url"`
}

// ParseProductJSON разбирает JSON видео Red Bull TV.
func ParseProductJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp rbResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Red Bull TV: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	streamURL := resp.VideoURL
	if streamURL == "" {
		return nil, fmt.Errorf("поток Red Bull TV %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration / 1000,
		Thumbnail:   resp.Thumbnail,
		Uploader:    "Red Bull TV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "redbulltv",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
