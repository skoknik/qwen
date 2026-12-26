// Package moviepilot — экстрактор Moviepilot moviepilot.de (1-to-1 аналог yt_dlp/extractor/moviepilot.py).
package moviepilot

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

func (e *Extractor) Name() string { return "moviepilot" }

func (e *Extractor) Domains() []string {
	return []string{"moviepilot.de", "www.moviepilot.de"}
}

var reMoviepilotPath = regexp.MustCompile(`/movies/([^/?#]+)/(?:trailer|videos)/?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMoviepilotPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "moviepilot"
	if m := reMoviepilotPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.moviepilot.de/api/videos/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Moviepilot API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mpVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseVideoJSON разбирает JSON трейлера Moviepilot.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v mpVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Moviepilot: %w", err)
	}
	if v.ID != "" {
		id = v.ID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "moviepilot",
	}
	if v.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "moviepilot-hls",
			URL:      v.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "moviepilot-mp4",
			URL:      v.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Moviepilot %s не найдены", id)
	}
	return info, nil
}
