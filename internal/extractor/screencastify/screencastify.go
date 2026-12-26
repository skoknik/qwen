// Package screencastify — экстрактор Screencastify screencastify.com (1-to-1 аналог yt_dlp/extractor/screencastify.py).
package screencastify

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

func (e *Extractor) Name() string { return "screencastify" }

func (e *Extractor) Domains() []string {
	return []string{"watch.screencastify.com", "app.screencastify.com", "screencastify.com"}
}

var reScreencastifyID = regexp.MustCompile(`/(?:v|watch)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reScreencastifyID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reScreencastifyID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Screencastify из %s", u)
	}
	apiURL := "https://umbrella.svc.screencastify.com/api/umbrellaService/watch/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Screencastify API: %w", err)
	}
	return ParseWatchJSON(raw, m[1], u.String())
}

type scfWatch struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnailUrl"`
	ManifestURL string  `json:"manifestUrl"`
	DownloadURL string  `json:"downloadUrl"`
}

// ParseWatchJSON разбирает JSON Screencastify Watch API.
func ParseWatchJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var w scfWatch
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, fmt.Errorf("разбор JSON Screencastify: %w", err)
	}
	id := w.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       w.Title,
		Description: w.Description,
		Duration:    w.Duration,
		Thumbnail:   w.Thumbnail,
		Uploader:    "Screencastify",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "screencastify",
	}
	if w.ManifestURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: w.ManifestURL, ManifestURL: w.ManifestURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if w.DownloadURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: w.DownloadURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Screencastify %s не найдены", id)
	}
	return info, nil
}
