// Package breitbart — экстрактор Breitbart breitbart.com (1-to-1 аналог yt_dlp/extractor/breitbart.py).
package breitbart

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

func (e *Extractor) Name() string { return "breitbart" }

func (e *Extractor) Domains() []string {
	return []string{"breitbart.com", "www.breitbart.com"}
}

var reBreitbartPath = regexp.MustCompile(`^/(?:clips|videos|politics|economy|tech|entertainment)/\d{4}/\d{2}/\d{2}/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBreitbartPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBreitbartPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Breitbart из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Breitbart HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var (
	reBBMediaID = regexp.MustCompile(`data-video-id="([A-Za-z0-9_-]+)"`)
	reBBLD      = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)
)

type breitbartLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
}

// ParsePageHTML извлекает VideoObject JSON-LD или JWPlayer media-id Breitbart.
func ParsePageHTML(html []byte, slug, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         slug,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "breitbart",
	}
	if m := reBBMediaID.FindSubmatch(html); m != nil {
		info.ID = string(m[1])
		m3u8 := "https://cdn.jwplayer.com/manifests/" + info.ID + ".m3u8"
		info.Formats = append(info.Formats, model.Format{
			ID: "jw-hls", URL: m3u8, ManifestURL: m3u8,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if m := reBBLD.FindSubmatch(html); m != nil {
		var ld breitbartLD
		if err := json.Unmarshal(m[1], &ld); err == nil {
			if ld.Name != "" {
				info.Title = ld.Name
			}
			info.Description = ld.Description
			info.Thumbnail = ld.ThumbnailURL
			if ld.ContentURL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID: "ld-mp4", URL: ld.ContentURL,
					Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопоток Breitbart %s не найден", slug)
	}
	return info, nil
}
