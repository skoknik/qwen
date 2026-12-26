// Package platzi — экстрактор Platzi platzi.com (1-to-1 аналог yt_dlp/extractor/platzi.py).
package platzi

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

func (e *Extractor) Name() string { return "platzi" }

func (e *Extractor) Domains() []string {
	return []string{"platzi.com", "www.platzi.com"}
}

var rePlatziPath = regexp.MustCompile(`/clases/(\d+)-[^/]+/(\d+)-[^/?#]+`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePlatziPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "platzi"
	if m := rePlatziPath.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Platzi: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var rePlatziData = regexp.MustCompile(`(?s)window\.initialProps\s*=\s*(\{.*?\});`)

type platziProps struct {
	Material struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Poster      string  `json:"poster"`
		HLS         string  `json:"hls"`
	} `json:"material"`
}

// ParsePageHTML разбирает window.initialProps лекции Platzi.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := rePlatziData.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("данные лекции Platzi %s не найдены", id)
	}
	var p platziProps
	if err := json.Unmarshal([]byte(m[1]), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Platzi: %w", err)
	}
	mat := p.Material
	if mat.HLS == "" {
		return nil, fmt.Errorf("поток Platzi %s не найден", id)
	}
	if mat.ID != "" {
		id = mat.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       mat.Title,
		Description: mat.Description,
		Duration:    mat.Duration,
		Thumbnail:   mat.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "platzi",
		Formats: []model.Format{{
			ID:       "platzi-hls",
			URL:      mat.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
