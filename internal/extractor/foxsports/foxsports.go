// Package foxsports — экстрактор FOX Sports foxsports.com (1-to-1 аналог yt_dlp/extractor/foxsports.py).
package foxsports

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

func (e *Extractor) Name() string { return "foxsports" }

func (e *Extractor) Domains() []string {
	return []string{"foxsports.com", "www.foxsports.com"}
}

var reFoxSportsID = regexp.MustCompile(`/watch/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFoxSportsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFoxSportsID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID FOX Sports из %s", u)
	}
	apiURL := "https://api.foxsports.com/bifrost/v1/watch/video/" + url.PathEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("FOX Sports API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type foxSportsResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"imageUrl"`
	PlaybackURL string  `json:"playbackUrl"`
}

// ParseVideoJSON разбирает JSON видео FOX Sports.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r foxSportsResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON FOX Sports: %w", err)
	}
	id := r.ID
	if id == "" {
		id = fallbackID
	}
	if r.PlaybackURL == "" {
		return nil, fmt.Errorf("поток FOX Sports %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       r.Title,
		Description: r.Description,
		Duration:    r.Duration,
		Thumbnail:   r.Thumbnail,
		Uploader:    "FOX Sports",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "foxsports",
		Formats: []model.Format{{
			ID: "hls", URL: r.PlaybackURL, ManifestURL: r.PlaybackURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
