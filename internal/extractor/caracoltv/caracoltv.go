// Package caracoltv — экстрактор Caracol TV caracoltv.com (1-to-1 аналог yt_dlp/extractor/caracoltv.py).
package caracoltv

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

func (e *Extractor) Name() string { return "caracoltv" }

func (e *Extractor) Domains() []string {
	return []string{"caracoltv.com", "www.caracoltv.com", "play.caracoltv.com"}
}

var reCaracolPath = regexp.MustCompile(`^/(?:video|capitulo|programas|noticias)/[^/?#]+`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCaracolPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("caracoltv HTML: %w", err)
	}
	return ParsePageHTML(body, u.String())
}

var (
	reCaracolData = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)
	reCaracolM3U8 = regexp.MustCompile(`https?://[^"'\s]+\.m3u8(?:\?[^"'\s]*)?`)
)

type caracolLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
	EmbedURL     string `json:"embedUrl"`
}

// ParsePageHTML извлекает VideoObject JSON-LD и HLS-поток Caracol TV.
func ParsePageHTML(html []byte, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         pageURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "caracoltv",
	}
	if m := reCaracolData.FindSubmatch(html); m != nil {
		var ld caracolLD
		if err := json.Unmarshal(m[1], &ld); err == nil {
			info.Title = ld.Name
			info.Description = ld.Description
			info.Thumbnail = ld.ThumbnailURL
			if ld.ContentURL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID: "ld-stream", URL: ld.ContentURL, ManifestURL: ld.ContentURL,
					Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		if m := reCaracolM3U8.Find(html); m != nil {
			u := string(m)
			info.Formats = append(info.Formats, model.Format{
				ID: "hls", URL: u, ManifestURL: u,
				Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки caracoltv не найдены на %s", pageURL)
	}
	return info, nil
}
