// Package charlierose — экстрактор архива Charlie Rose charlierose.com (1-to-1 аналог yt_dlp/extractor/charlierose.py).
package charlierose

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

func (e *Extractor) Name() string { return "charlierose" }

func (e *Extractor) Domains() []string {
	return []string{"charlierose.com", "www.charlierose.com"}
}

var reCRID = regexp.MustCompile(`/videos/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCRID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Charlie Rose из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Charlie Rose HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var (
	reCRTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reCRThumb = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reCRSrc   = regexp.MustCompile(`<source[^>]+src="([^"]+)"`)
)

// ParsePageHTML разбирает страницу видео charlierose.com/videos/<id>.
func ParsePageHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "charlierose",
	}
	if m := reCRTitle.FindSubmatch(html); m != nil {
		info.Title = string(m[1])
	}
	if m := reCRThumb.FindSubmatch(html); m != nil {
		info.Thumbnail = string(m[1])
	}
	for i, m := range reCRSrc.FindAllSubmatch(html, -1) {
		u := string(m[1])
		proto := "https"
		if regexp.MustCompile(`\.m3u8`).MatchString(u) {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("cr-%d", i), URL: u, ManifestURL: u,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("источники видео Charlie Rose %s не найдены", id)
	}
	return info, nil
}
