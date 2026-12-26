// Package craftsy — экстрактор видеокурсов Craftsy craftsy.com (1-to-1 аналог yt_dlp/extractor/craftsy.py).
package craftsy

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

func (e *Extractor) Name() string { return "craftsy" }

func (e *Extractor) Domains() []string {
	return []string{"craftsy.com", "www.craftsy.com"}
}

var reCraftsyPath = regexp.MustCompile(`/(?:class|video)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCraftsyPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCraftsyPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Craftsy из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Craftsy HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var reCraftsyLD = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type craftsyLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML извлекает VideoObject JSON-LD со страницы Craftsy.
func ParsePageHTML(html []byte, slug, pageURL string) (*model.VideoInfo, error) {
	m := reCraftsyLD.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("VideoObject Craftsy не найден на %s", pageURL)
	}
	var ld craftsyLD
	if err := json.Unmarshal(m[1], &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Craftsy: %w", err)
	}
	if ld.ContentURL == "" {
		return nil, fmt.Errorf("поток Craftsy %s не найден", slug)
	}
	return &model.VideoInfo{
		ID:          slug,
		Title:       ld.Name,
		Description: ld.Description,
		Thumbnail:   ld.ThumbnailURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "craftsy",
		Formats: []model.Format{{
			ID: "hls", URL: ld.ContentURL, ManifestURL: ld.ContentURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
