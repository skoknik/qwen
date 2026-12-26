// Package nintendo — экстрактор Nintendo Direct и трейлеров nintendo.com (1-to-1 аналог yt_dlp/extractor/nintendo.py).
package nintendo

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

func (e *Extractor) Name() string { return "nintendo" }

func (e *Extractor) Domains() []string {
	return []string{"nintendo.com", "www.nintendo.com", "nintendo.co.jp", "www.nintendo.co.jp"}
}

var reNintendoPath = regexp.MustCompile(`/(?:nintendo-direct|us/nintendo-direct|store/products)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNintendoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNintendoPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Nintendo из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Nintendo HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var (
	reNinLD   = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)
	reNinM3U8 = regexp.MustCompile(`https?://[^"'\s]+\.(?:m3u8|mp4)(?:\?[^"'\s]*)?`)
)

type nintendoLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML извлекает VideoObject или видеопоток со страницы Nintendo.
func ParsePageHTML(html []byte, slug, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         slug,
		Uploader:   "Nintendo",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "nintendo",
	}
	if m := reNinLD.FindSubmatch(html); m != nil {
		var ld nintendoLD
		if err := json.Unmarshal(m[1], &ld); err == nil {
			info.Title = ld.Name
			info.Description = ld.Description
			info.Thumbnail = ld.ThumbnailURL
			if ld.ContentURL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID: "ld-video", URL: ld.ContentURL, ManifestURL: ld.ContentURL,
					Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		if m := reNinM3U8.Find(html); m != nil {
			u := string(m)
			proto := "https"
			if regexp.MustCompile(`\.m3u8`).MatchString(u) {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID: "nintendo-stream", URL: u, ManifestURL: u,
				Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопоток Nintendo %s не найден", slug)
	}
	return info, nil
}
