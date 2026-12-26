// Package lastfm — экстрактор Last.fm last.fm (1-to-1 аналог yt_dlp/extractor/lastfm.py).
package lastfm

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

func (e *Extractor) Name() string { return "lastfm" }

func (e *Extractor) Domains() []string {
	return []string{"last.fm", "www.last.fm"}
}

var reLastFMPath = regexp.MustCompile(`/music/([^/?#]+)/([^/?#]+)/([^/?#]+)`)
var reLastFMYT = regexp.MustCompile(`data-youtube-id=["']([A-Za-z0-9_-]{11})["']`)
var reLastFMTitle = regexp.MustCompile(`<meta\s+property=["']og:title["']\s+content=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLastFMPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLastFMPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь трек Last.fm из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Last.fm: %w", err)
	}
	return ParseTrackHTML(string(page), m[1], m[3], u.String())
}

// ParseTrackHTML извлекает связанное видео YouTube со страницы трека Last.fm.
func ParseTrackHTML(html, artist, track, pageURL string) (*model.VideoInfo, error) {
	ym := reLastFMYT.FindStringSubmatch(html)
	if ym == nil {
		return nil, fmt.Errorf("видео YouTube для трека Last.fm %s не найдено", track)
	}
	ytID := ym[1]
	title := artist + " - " + track
	if tm := reLastFMTitle.FindStringSubmatch(html); tm != nil {
		title = tm[1]
	}
	ytURL := "https://www.youtube.com/watch?v=" + ytID
	return &model.VideoInfo{
		ID:         ytID,
		Title:      title,
		Artist:     artist,
		Track:      track,
		Uploader:   artist,
		URL:        ytURL,
		WebpageURL: pageURL,
		Extractor:  "lastfm",
		Entries: []*model.VideoInfo{{
			ID:         ytID,
			Title:      title,
			URL:        ytURL,
			WebpageURL: ytURL,
			Extractor:  "youtube",
		}},
	}, nil
}
