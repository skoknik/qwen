// Package atscaleconf — экстрактор @Scale Conference atscaleconference.com (1-to-1 аналог yt_dlp/extractor/atscaleconf.py).
package atscaleconf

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

func (e *Extractor) Name() string { return "atscaleconf" }

func (e *Extractor) Domains() []string {
	return []string{"atscaleconference.com", "www.atscaleconference.com"}
}

var (
	reAtScaleSlug  = regexp.MustCompile(`/videos/([^/?#]+)`)
	reAtScaleTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reAtScaleThumb = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reAtScaleMP4   = regexp.MustCompile(`(?:<source[^>]+src="|videoUrl['"]?\s*[:=]\s*['"])(https?://[^'"]+\.(?:mp4|m3u8)[^'"]*)['"]`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAtScaleSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAtScaleSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug @Scale из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("@Scale HTML: %w", err)
	}
	return ParsePageHTML(string(raw), m[1], u.String())
}

// ParsePageHTML извлекает видеодоклад со страницы atscaleconference.com.
func ParsePageHTML(html, slug, pageURL string) (*model.VideoInfo, error) {
	title := slug
	if m := reAtScaleTitle.FindStringSubmatch(html); m != nil {
		title = m[1]
	}
	var thumb string
	if m := reAtScaleThumb.FindStringSubmatch(html); m != nil {
		thumb = m[1]
	}
	info := &model.VideoInfo{
		ID:         slug,
		Title:      title,
		Thumbnail:  thumb,
		Uploader:   "@Scale Conference",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "atscaleconf",
	}
	for i, m := range reAtScaleMP4.FindAllStringSubmatch(html, -1) {
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("video-%d", i), URL: m[1],
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео @Scale %s не найдено", slug)
	}
	return info, nil
}
