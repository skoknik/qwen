// Package ctsnews — экстрактор CTS News news.cts.com.tw (1-to-1 аналог yt_dlp/extractor/ctsnews.py).
package ctsnews

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "ctsnews" }

func (e *Extractor) Domains() []string {
	return []string{"news.cts.com.tw", "cts.com.tw"}
}

var reCTSID = regexp.MustCompile(`/cts/[^/]+/\d+/(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCTSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCTSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID CTS News из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("CTS News HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var (
	reCTSTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reCTSThumb = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reCTSVideo = regexp.MustCompile(`https?://[^"'\s]+\.(?:mp4|m3u8)(?:\?[^"'\s]*)?`)
)

// ParsePageHTML разбирает страницу новости news.cts.com.tw.
func ParsePageHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ctsnews",
	}
	if m := reCTSTitle.FindSubmatch(html); m != nil {
		info.Title = string(m[1])
	}
	if m := reCTSThumb.FindSubmatch(html); m != nil {
		info.Thumbnail = string(m[1])
	}
	if m := reCTSVideo.Find(html); m != nil {
		u := string(m)
		proto := "https"
		if regexp.MustCompile(`\.m3u8`).MatchString(u) {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: "cts-video", URL: u, ManifestURL: u,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопоток CTS News %s не найден", id)
	}
	return info, nil
}
