// Package telemb — экстрактор Télé MB telemb.be (1-to-1 аналог yt_dlp/extractor/telemb.py).
package telemb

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

func (e *Extractor) Name() string { return "telemb" }

func (e *Extractor) Domains() []string {
	return []string{"telemb.be", "www.telemb.be"}
}

var reTeleMBPath = regexp.MustCompile(`/article/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTeleMBPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "telemb"
	if m := reTeleMBPath.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://www.telemb.be/api/article/%s", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TeleMB: %w", err)
	}
	return ParseArticleJSON(raw, slug, u.String())
}

type telembArticle struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseArticleJSON разбирает JSON-метаданные сюжета Télé MB.
func ParseArticleJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var a telembArticle
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return nil, fmt.Errorf("разбор JSON TeleMB: %w", err)
	}
	id := slug
	if a.ID != "" {
		id = a.ID
	}
	var formats []model.Format
	if a.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "telemb-hls",
			URL:      a.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if a.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "telemb-mp4",
			URL:      a.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TeleMB %s не найдены", id)
	}
	title := a.Title
	if title == "" {
		title = "Télé MB " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "telemb",
		Formats:     formats,
	}, nil
}
