// Package nationalgeographic — экстрактор National Geographic nationalgeographic.com (1-to-1 аналог yt_dlp/extractor/nationalgeographic.py).
package nationalgeographic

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

func (e *Extractor) Name() string { return "nationalgeographic" }

func (e *Extractor) Domains() []string {
	return []string{"nationalgeographic.com", "www.nationalgeographic.com", "video.nationalgeographic.com"}
}

var reNatGeoPath = regexp.MustCompile(`^/video/(?:tv|shorts|news|animals)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNatGeoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNatGeoPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug National Geographic из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("National Geographic HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var reNatGeoLD = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type natGeoLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML извлекает VideoObject JSON-LD со страницы National Geographic.
func ParsePageHTML(html []byte, slug, pageURL string) (*model.VideoInfo, error) {
	m := reNatGeoLD.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("VideoObject National Geographic не найден на %s", pageURL)
	}
	var ld natGeoLD
	if err := json.Unmarshal(m[1], &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD National Geographic: %w", err)
	}
	if ld.ContentURL == "" {
		return nil, fmt.Errorf("поток National Geographic %s не найден", slug)
	}
	return &model.VideoInfo{
		ID:          slug,
		Title:       ld.Name,
		Description: ld.Description,
		Thumbnail:   ld.ThumbnailURL,
		Uploader:    "National Geographic",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nationalgeographic",
		Formats: []model.Format{{
			ID: "hls", URL: ld.ContentURL, ManifestURL: ld.ContentURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
