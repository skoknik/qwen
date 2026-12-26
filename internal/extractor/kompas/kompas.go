// Package kompas — экстрактор Kompas.com / KompasTV (Индонезия) video.kompas.com (1-to-1 аналог yt_dlp/extractor/kompas.py).
package kompas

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

func (e *Extractor) Name() string { return "kompas" }

func (e *Extractor) Domains() []string {
	return []string{"video.kompas.com", "kompas.com", "www.kompas.com"}
}

var reKompasPath = regexp.MustCompile(`/watch/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKompasPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "kompas"
	if m := reKompasPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Kompas: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reKompasLD = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type kompasLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML разбирает JSON-LD VideoObject страницы Kompas Video.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reKompasLD.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("видео Kompas %s не найдено", id)
	}
	var ld kompasLD
	if err := json.Unmarshal([]byte(m[1]), &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Kompas: %w", err)
	}
	if ld.ContentURL == "" {
		return nil, fmt.Errorf("поток Kompas %s не найден", id)
	}
	title := ld.Name
	if title == "" {
		title = "Kompas " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ld.Description,
		Thumbnail:   ld.ThumbnailURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "kompas",
		Formats: []model.Format{{
			ID:       "kompas-hls",
			URL:      ld.ContentURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
