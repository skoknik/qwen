// Package hungama — экстрактор Hungama (Индия, музыка и видео) hungama.com (1-to-1 аналог yt_dlp/extractor/hungama.py).
package hungama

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

func (e *Extractor) Name() string { return "hungama" }

func (e *Extractor) Domains() []string {
	return []string{"hungama.com", "www.hungama.com"}
}

var reHungamaPath = regexp.MustCompile(`/(?:video|song|movie)/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHungamaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "hungama"
	if m := reHungamaPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.hungama.com/audio-player-data/track/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Hungama: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type hungamaMedia struct {
	Title     string  `json:"song_name"`
	Artist    string  `json:"singer_name"`
	Duration  float64 `json:"duration"`
	Image     string  `json:"img_src"`
	MediaURL  string  `json:"file"`
	MediaType string  `json:"type"`
}

// ParseMediaJSON разбирает JSON-ответ плеера Hungama.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m hungamaMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Hungama: %w", err)
	}
	if m.MediaURL == "" {
		return nil, fmt.Errorf("медиапоток Hungama %s не найден", id)
	}
	isVideo := m.MediaType == "video"
	ext := "mp3"
	if isVideo {
		ext = "m3u8"
	}
	title := m.Title
	if title == "" {
		title = "Hungama " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   m.Artist,
		Duration:   m.Duration,
		Thumbnail:  m.Image,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "hungama",
		Formats: []model.Format{{
			ID:       "hungama-default",
			URL:      m.MediaURL,
			Ext:      ext,
			Protocol: "https",
			HasVideo: isVideo,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
