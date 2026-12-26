// Package biobiochiletv — экстрактор BioBioChile TV biobiochile.cl (1-to-1 аналог yt_dlp/extractor/biobiochiletv.py).
package biobiochiletv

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

func (e *Extractor) Name() string { return "biobiochiletv" }

func (e *Extractor) Domains() []string {
	return []string{"biobiochile.cl", "www.biobiochile.cl"}
}

var reBioBioPath = regexp.MustCompile(`/biobiotv/[^/?#]+/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBioBioPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBioBioPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID BioBioChile TV из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("BioBioChile TV HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var (
	reBBTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reBBThumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reBBStream = regexp.MustCompile(`https?://[^"'\s]+\.(?:m3u8|mp4)(?:\?[^"'\s]*)?`)
)

// ParsePageHTML разбирает страницу biobiochile.cl/biobiotv/.
func ParsePageHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "biobiochiletv",
	}
	if m := reBBTitle.FindSubmatch(html); m != nil {
		info.Title = string(m[1])
	}
	if m := reBBThumb.FindSubmatch(html); m != nil {
		info.Thumbnail = string(m[1])
	}
	if m := reBBStream.Find(html); m != nil {
		u := string(m)
		proto := "https"
		if regexp.MustCompile(`\.m3u8`).MatchString(u) {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: "biobio-stream", URL: u, ManifestURL: u,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопоток BioBioChile TV %s не найден", id)
	}
	return info, nil
}
