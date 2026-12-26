// Package seznamzpravy — экстрактор Seznam Zprávy seznamzpravy.cz (1-to-1 аналог yt_dlp/extractor/seznamzpravy.py).
package seznamzpravy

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

func (e *Extractor) Name() string { return "seznamzpravy" }

func (e *Extractor) Domains() []string {
	return []string{"seznamzpravy.cz", "www.seznamzpravy.cz", "novinky.cz", "www.novinky.cz"}
}

var reSeznamID = regexp.MustCompile(`/clanek/[^/?#]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSeznamID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSeznamID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Seznam Zprávy из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Seznam Zprávy HTML: %w", err)
	}
	return ParseArticleHTML(body, m[1], u.String())
}

var reSeznamLD = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type seznamLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParseArticleHTML разбирает VideoObject JSON-LD со страницы Seznam Zprávy.
func ParseArticleHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	m := reSeznamLD.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("VideoObject Seznam Zprávy не найден на %s", pageURL)
	}
	var ld seznamLD
	if err := json.Unmarshal(m[1], &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Seznam Zprávy: %w", err)
	}
	if ld.ContentURL == "" {
		return nil, fmt.Errorf("поток Seznam Zprávy %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ld.Name,
		Description: ld.Description,
		Thumbnail:   ld.ThumbnailURL,
		Uploader:    "Seznam Zprávy",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "seznamzpravy",
		Formats: []model.Format{{
			ID: "hls", URL: ld.ContentURL, ManifestURL: ld.ContentURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
