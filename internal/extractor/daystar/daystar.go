// Package daystar — экстрактор Daystar TV daystar.tv (1-to-1 аналог yt_dlp/extractor/daystar.py).
package daystar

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

func (e *Extractor) Name() string { return "daystar" }

func (e *Extractor) Domains() []string {
	return []string{"daystar.tv", "www.daystar.tv", "player.daystar.tv"}
}

var reDaystarPath = regexp.MustCompile(`/(?:videos|player)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDaystarPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "daystar"
	if m := reDaystarPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Daystar: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reDaystarTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reDaystarThumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reDaystarStream = regexp.MustCompile(`(https?://[^"'\s]+\.m3u8[^"'\s]*)`)
)

// ParsePageHTML разбирает страницу плеера Daystar TV.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reDaystarStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("HLS-поток Daystar %s не найден", id)
	}
	title := "Daystar " + id
	if tm := reDaystarTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reDaystarThumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "daystar",
		Formats: []model.Format{{
			ID:       "daystar-hls",
			URL:      sm[1],
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
