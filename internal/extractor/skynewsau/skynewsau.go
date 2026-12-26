// Package skynewsau — экстрактор Sky News Australia skynews.com.au (1-to-1 аналог yt_dlp/extractor/skynewsau.py).
package skynewsau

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

func (e *Extractor) Name() string { return "skynewsau" }

func (e *Extractor) Domains() []string {
	return []string{"skynews.com.au", "www.skynews.com.au"}
}

var reSkyAUPath = regexp.MustCompile(`/(?:video|australia-news|world-news|business|opinion)/[^/?#]+/([0-9a-fA-F]{32})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSkyAUPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSkyAUPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Sky News AU из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Sky News AU HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var reSkyAULD = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type skyAULD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML извлекает VideoObject JSON-LD со страницы Sky News Australia.
func ParsePageHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	m := reSkyAULD.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("VideoObject Sky News AU не найден на %s", pageURL)
	}
	var ld skyAULD
	if err := json.Unmarshal(m[1], &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD Sky News AU: %w", err)
	}
	if ld.ContentURL == "" {
		return nil, fmt.Errorf("поток Sky News AU %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ld.Name,
		Description: ld.Description,
		Thumbnail:   ld.ThumbnailURL,
		Uploader:    "Sky News Australia",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "skynewsau",
		Formats: []model.Format{{
			ID: "hls", URL: ld.ContentURL, ManifestURL: ld.ContentURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
