// Package pornotube — экстрактор PornoTube pornotube.com (1-to-1 аналог yt_dlp/extractor/pornotube.py).
package pornotube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "pornotube" }

func (e *Extractor) Domains() []string {
	return []string{"pornotube.com", "www.pornotube.com"}
}

var rePTID = regexp.MustCompile(`/m/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePTID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "pornotube"
	if m := rePTID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.pornotube.com/v1/media/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PornoTube: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type pornotubeMedia struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	MediaURL string  `json:"mediaUrl"`
}

// ParseMediaJSON разбирает JSON-ответ API PornoTube.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m pornotubeMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON PornoTube: %w", err)
	}
	if strings.TrimSpace(m.MediaURL) == "" {
		return nil, fmt.Errorf("поток PornoTube %s не найден", id)
	}
	title := strings.TrimSpace(m.Title)
	if title == "" {
		title = "PornoTube " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   m.Duration,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pornotube",
		Formats: []model.Format{{
			ID:       "pornotube-mp4",
			URL:      m.MediaURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
