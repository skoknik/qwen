// Package nzz — экстрактор Neue Zürcher Zeitung nzz.ch (1-to-1 аналог yt_dlp/extractor/nzz.py).
package nzz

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

func (e *Extractor) Name() string { return "nzz" }

func (e *Extractor) Domains() []string {
	return []string{"nzz.ch", "www.nzz.ch"}
}

var reNZZID = regexp.MustCompile(`/[^/?#]+-ld\.(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNZZID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNZZID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID NZZ из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("NZZ HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var reNZZLD = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type nzzLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML разбирает VideoObject JSON-LD со страницы NZZ.
func ParsePageHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	m := reNZZLD.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("VideoObject NZZ не найден на %s", pageURL)
	}
	var ld nzzLD
	if err := json.Unmarshal(m[1], &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD NZZ: %w", err)
	}
	if ld.ContentURL == "" {
		return nil, fmt.Errorf("поток NZZ %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ld.Name,
		Description: ld.Description,
		Thumbnail:   ld.ThumbnailURL,
		Uploader:    "NZZ",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nzz",
		Formats: []model.Format{{
			ID: "hls", URL: ld.ContentURL, ManifestURL: ld.ContentURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
