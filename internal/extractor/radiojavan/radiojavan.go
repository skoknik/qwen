// Package radiojavan — экстрактор Radio Javan radiojavan.com (1-to-1 аналог yt_dlp/extractor/radiojavan.py).
package radiojavan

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

func (e *Extractor) Name() string { return "radiojavan" }

func (e *Extractor) Domains() []string {
	return []string{"radiojavan.com", "www.radiojavan.com", "play.radiojavan.com"}
}

var reRJPath = regexp.MustCompile(`/(?:videos/video|mp3s/mp3|podcasts/podcast)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRJPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRJPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Radio Javan из %s", u)
	}
	apiURL := "https://www.radiojavan.com/api2/video?id=" + url.QueryEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Radio Javan API: %w", err)
	}
	return ParseMediaJSON(raw, m[1], u.String())
}

type rjMedia struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Artist   string  `json:"artist"`
	Duration float64 `json:"duration"`
	Photo    string  `json:"photo"`
	Link     string  `json:"link"`
	HLSLink  string  `json:"hls_link"`
}

// ParseMediaJSON разбирает JSON медиа Radio Javan.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var m rjMedia
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Radio Javan: %w", err)
	}
	id := m.ID
	if id == "" {
		id = fallbackID
	}
	uploader := m.Artist
	if uploader == "" {
		uploader = "Radio Javan"
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      m.Title,
		Duration:   m.Duration,
		Thumbnail:  m.Photo,
		Uploader:   uploader,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "radiojavan",
	}
	if m.HLSLink != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: m.HLSLink, ManifestURL: m.HLSLink,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if m.Link != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "direct", URL: m.Link,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Radio Javan %s не найдены", id)
	}
	return info, nil
}
