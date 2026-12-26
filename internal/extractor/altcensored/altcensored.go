// Package altcensored — экстрактор altCensored altcensored.com (1-to-1 аналог yt_dlp/extractor/altcensored.py).
package altcensored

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

func (e *Extractor) Name() string { return "altcensored" }

func (e *Extractor) Domains() []string {
	return []string{"altcensored.com", "www.altcensored.com"}
}

var (
	reVideoID = regexp.MustCompile(`(?:[?&]v=|/watch/)([A-Za-z0-9_-]{11})`)
	reTitle   = regexp.MustCompile(`<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reThumb   = regexp.MustCompile(`<meta[^>]+property=["']og:image["'][^>]+content=["']([^"']+)["']`)
	reSource  = regexp.MustCompile(`<source[^>]+src=["']([^"']+\.(?:mp4|webm|m3u8)[^"']*)["']`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideoID.MatchString(u.Path+"?"+u.RawQuery) && (u.Path == "/watch" || reVideoID.MatchString(u.Path))
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "altcensored"
	if m := reVideoID.FindStringSubmatch(u.Path + "?" + u.RawQuery); m != nil {
		id = m[1]
	}
	raw, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("altCensored: %w", err)
	}
	return ParseHTML(raw, id, u.String())
}

// ParseHTML извлекает видеопотоки и метаданные со страницы altCensored.
func ParseHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	matches := reSource.FindAllStringSubmatch(html, -1)
	var formats []model.Format
	for i, m := range matches {
		src := m[1]
		ext := "mp4"
		proto := "https"
		if regexp.MustCompile(`\.m3u8`).MatchString(src) {
			ext = "m3u8"
			proto = "m3u8_native"
		} else if regexp.MustCompile(`\.webm`).MatchString(src) {
			ext = "webm"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("alt-%d", i+1),
			URL:      src,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки altCensored %s не найдены", id)
	}
	title := "altCensored " + id
	if m := reTitle.FindStringSubmatch(html); m != nil && m[1] != "" {
		title = m[1]
	}
	thumb := ""
	if m := reThumb.FindStringSubmatch(html); m != nil {
		thumb = m[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "altcensored",
		Formats:    formats,
	}, nil
}
