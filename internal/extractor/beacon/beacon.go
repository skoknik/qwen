// Package beacon — экстрактор Beacon.tv beacon.tv (1-to-1 аналог yt_dlp/extractor/beacon.py).
package beacon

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

func (e *Extractor) Name() string { return "beacon" }

func (e *Extractor) Domains() []string {
	return []string{"beacon.tv", "www.beacon.tv"}
}

var reBeaconSlug = regexp.MustCompile(`/content/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBeaconSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "beacon"
	if m := reBeaconSlug.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://beacon.tv/api/content/%s", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Beacon: %w", err)
	}
	return ParseContentJSON(raw, slug, u.String())
}

type beaconContent struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hls_url"`
	AudioURL    string  `json:"audio_url"`
}

// ParseContentJSON разбирает JSON-метаданные эпизода Beacon.tv.
func ParseContentJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var c beaconContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Beacon: %w", err)
	}
	id := slug
	if c.ID != "" {
		id = c.ID
	}
	var formats []model.Format
	if c.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "beacon-hls",
			URL:      c.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if c.AudioURL != "" {
		formats = append(formats, model.Format{
			ID:       "beacon-audio",
			URL:      c.AudioURL,
			Ext:      "m4a",
			Protocol: "https",
			HasAudio: true,
			Quality:  10128,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Beacon %s не найдены", id)
	}
	title := c.Title
	if title == "" {
		title = "Beacon " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Description,
		Duration:    c.Duration,
		Thumbnail:   c.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "beacon",
		Formats:     formats,
	}, nil
}
