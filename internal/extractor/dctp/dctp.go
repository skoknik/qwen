// Package dctp — экстрактор dctp.tv (1-to-1 аналог yt_dlp/extractor/dctp.py).
package dctp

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

func (e *Extractor) Name() string { return "dctp" }

func (e *Extractor) Domains() []string {
	return []string{"dctp.tv", "www.dctp.tv"}
}

var reDctpPath = regexp.MustCompile(`/filme/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDctpPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "dctp"
	if m := reDctpPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.dctp.tv/api/v1/films/%s.json", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("dctp: %w", err)
	}
	return ParseFilmJSON(raw, id, u.String())
}

type dctpFilm struct {
	UUID        string  `json:"uuid"`
	Title       string  `json:"title"`
	Teaser      string  `json:"teaser"`
	DurationMS  float64 `json:"duration_in_ms"`
	Thumbnail   string  `json:"thumbnail"`
	HLSManifest string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseFilmJSON разбирает JSON-метаданные фильма dctp.tv.
func ParseFilmJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var f dctpFilm
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		return nil, fmt.Errorf("разбор JSON dctp: %w", err)
	}
	var formats []model.Format
	if f.HLSManifest != "" {
		formats = append(formats, model.Format{
			ID:       "dctp-hls",
			URL:      f.HLSManifest,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if f.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "dctp-mp4",
			URL:      f.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки dctp %s не найдены", id)
	}
	title := f.Title
	if title == "" {
		title = "dctp.tv " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: f.Teaser,
		Duration:    f.DurationMS / 1000.0,
		Thumbnail:   f.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dctp",
		Formats:     formats,
	}, nil
}
