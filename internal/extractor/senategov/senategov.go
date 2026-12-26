// Package senategov — экстрактор U.S. Senate Video senate.gov (1-to-1 аналог yt_dlp/extractor/senategov.py).
package senategov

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

func (e *Extractor) Name() string { return "senategov" }

func (e *Extractor) Domains() []string {
	return []string{"senate.gov", "www.senate.gov"}
}

var reSenatePath = regexp.MustCompile(`/isvp/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSenatePath.MatchString(u.Path) || u.Query().Get("filename") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("filename")
	if id == "" {
		id = "senate"
	}
	apiURL := fmt.Sprintf("https://www.senate.gov/isvp/api/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("SenateGov: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type senateVideo struct {
	Title       string  `json:"title"`
	Committee   string  `json:"committee"`
	Duration    float64 `json:"duration"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные слушаний Сената США.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v senateVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON SenateGov: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("потоки SenateGov %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "U.S. Senate " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Committee,
		Duration:   v.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "senategov",
		Formats: []model.Format{
			{
				ID:       "senate-hls",
				URL:      v.HLSURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}
