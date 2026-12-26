// Package unistra — экстрактор Université de Strasbourg Utv utv.unistra.fr / pod.unistra.fr (1-to-1 аналог yt_dlp/extractor/unistra.py).
package unistra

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

func (e *Extractor) Name() string { return "unistra" }

func (e *Extractor) Domains() []string {
	return []string{"utv.unistra.fr", "pod.unistra.fr", "canalc2.tv"}
}

var reUnistraPath = regexp.MustCompile(`/video\.php`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUnistraPath.MatchString(u.Path) && u.Query().Get("id_video") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("id_video")
	if id == "" {
		id = "unistra"
	}
	apiURL := fmt.Sprintf("https://utv.unistra.fr/api/video/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Unistra: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type unistraVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MP4High     string  `json:"mp4High"`
	MP4Low      string  `json:"mp4Low"`
}

// ParseVideoJSON разбирает JSON-метаданные лекции Université de Strasbourg.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v unistraVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Unistra: %w", err)
	}
	var formats []model.Format
	if v.MP4High != "" {
		formats = append(formats, model.Format{
			ID:       "unistra-hd",
			URL:      v.MP4High,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if v.MP4Low != "" {
		formats = append(formats, model.Format{
			ID:       "unistra-sd",
			URL:      v.MP4Low,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Unistra %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Unistra " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "unistra",
		Formats:     formats,
	}, nil
}
