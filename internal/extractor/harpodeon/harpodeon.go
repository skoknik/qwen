// Package harpodeon — экстрактор Harpodeon harpodeon.com (1-to-1 аналог yt_dlp/extractor/harpodeon.py).
package harpodeon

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

func (e *Extractor) Name() string { return "harpodeon" }

func (e *Extractor) Domains() []string {
	return []string{"harpodeon.com", "www.harpodeon.com"}
}

var reFilmID = regexp.MustCompile(`/video/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFilmID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "harpodeon"
	if m := reFilmID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.harpodeon.com/api/video/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Harpodeon: %w", err)
	}
	return ParseFilmJSON(raw, id, u.String())
}

type harpFilm struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Director    string  `json:"director"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MP4         string  `json:"mp4"`
	HLS         string  `json:"hls"`
}

// ParseFilmJSON разбирает JSON-метаданные классического фильма Harpodeon.
func ParseFilmJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var f harpFilm
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		return nil, fmt.Errorf("разбор JSON Harpodeon: %w", err)
	}
	var formats []model.Format
	if f.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "harp-hls",
			URL:      f.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if f.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "harp-mp4",
			URL:      f.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Harpodeon %s не найдены", id)
	}
	title := f.Title
	if title == "" {
		title = "Harpodeon " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: f.Description,
		Uploader:    f.Director,
		Duration:    f.Duration,
		Thumbnail:   f.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "harpodeon",
		Formats:     formats,
	}, nil
}
