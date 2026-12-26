// Package rtnews — экстрактор RT News rt.com (1-to-1 аналог yt_dlp/extractor/rtnews.py).
package rtnews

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

func (e *Extractor) Name() string { return "rtnews" }

func (e *Extractor) Domains() []string {
	return []string{"rt.com", "www.rt.com", "russian.rt.com", "actualidad.rt.com", "arabic.rt.com", "de.rt.com"}
}

var reRTID = regexp.MustCompile(`^/[^/]+/(\d+)-([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RT News из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("RT News HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var (
	reRTLD   = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)
	reRTFile = regexp.MustCompile(`https?://[^"'\s]+\.(?:mp4|m3u8)(?:\?[^"'\s]*)?`)
)

type rtLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML разбирает VideoObject JSON-LD и медиапоток со страницы RT.
func ParsePageHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "rtnews",
	}
	if m := reRTLD.FindSubmatch(html); m != nil {
		var ld rtLD
		if err := json.Unmarshal(m[1], &ld); err == nil {
			info.Title = ld.Name
			info.Description = ld.Description
			info.Thumbnail = ld.ThumbnailURL
			if ld.ContentURL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID: "rt-ld", URL: ld.ContentURL,
					Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10800,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		if m := reRTFile.Find(html); m != nil {
			u := string(m)
			proto := "https"
			if regexp.MustCompile(`\.m3u8`).MatchString(u) {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID: "rt-stream", URL: u, ManifestURL: u,
				Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопоток RT News %s не найден", id)
	}
	return info, nil
}
