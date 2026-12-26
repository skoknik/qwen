// Package nfl — экстрактор NFL nfl.com/videos (1-to-1 аналог yt_dlp/extractor/nfl.py).
package nfl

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

func (e *Extractor) Name() string { return "nfl" }

func (e *Extractor) Domains() []string {
	return []string{"nfl.com", "www.nfl.com"}
}

var reNFLSlug = regexp.MustCompile(`/videos/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNFLSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNFLSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug NFL из %s", u)
	}
	slug := m[1]
	apiURL := "https://www.nfl.com/api/video/" + url.PathEscape(slug)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NFL video API: %w", err)
	}
	return ParseVideoJSON(raw, slug, u.String())
}

type nflVideo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	Thumbnail   string `json:"thumbnail"`
	PlaybackURL string `json:"playbackUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные видео NFL.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v nflVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON NFL: %w", err)
	}
	if v.PlaybackURL == "" {
		return nil, fmt.Errorf("поток NFL %s не найден", id)
	}
	if v.ID != "" {
		id = v.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    float64(v.Duration),
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nfl",
		Formats: []model.Format{{
			ID:       "nfl-hls",
			URL:      v.PlaybackURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
