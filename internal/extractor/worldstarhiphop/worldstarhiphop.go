// Package worldstarhiphop — экстрактор WorldStarHipHop worldstarhiphop.com (1-to-1 аналог yt_dlp/extractor/worldstarhiphop.py).
package worldstarhiphop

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

func (e *Extractor) Name() string { return "worldstarhiphop" }

func (e *Extractor) Domains() []string {
	return []string{"worldstarhiphop.com", "www.worldstarhiphop.com", "m.worldstarhiphop.com"}
}

var reWSHHID = regexp.MustCompile(`v=(wshh[A-Za-z0-9]+)`)
var reWSHHSrc = regexp.MustCompile(`<source[^>]+src=["'](https?://[^"']+\.mp4)["']`)
var reWSHHTitle = regexp.MustCompile(`<meta\s+property=["']og:title["']\s+content=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWSHHID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWSHHID.FindStringSubmatch(u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID WorldStarHipHop из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка WorldStarHipHop: %w", err)
	}
	return ParseVideoHTML(string(page), id, u.String())
}

// ParseVideoHTML извлекает поток MP4 со страницы WorldStarHipHop.
func ParseVideoHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	sm := reWSHHSrc.FindStringSubmatch(html)
	if sm == nil {
		return nil, fmt.Errorf("поток WorldStarHipHop %s не найден", id)
	}
	title := "WorldStarHipHop " + id
	if tm := reWSHHTitle.FindStringSubmatch(html); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   "WorldStarHipHop",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "worldstarhiphop",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      sm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
