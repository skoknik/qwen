// Package footyroom — экстрактор FootyRoom (футбольные обзоры) footyroom.co (1-to-1 аналог yt_dlp/extractor/footyroom.py).
package footyroom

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

func (e *Extractor) Name() string { return "footyroom" }

func (e *Extractor) Domains() []string {
	return []string{"footyroom.co", "www.footyroom.co", "footyroom.com"}
}

var reFootyPath = regexp.MustCompile(`/matches/(\d+)/highlights`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFootyPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "footyroom"
	if m := reFootyPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("FootyRoom: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reFRTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reFRThumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reFRStream = regexp.MustCompile(`(https?://[^"'\s]+\.(?:mp4|m3u8)[^"'\s]*)`)
)

// ParsePageHTML извлекает видеообзор матча со страницы footyroom.co.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reFRStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("обзор FootyRoom %s не найден", id)
	}
	title := "FootyRoom " + id
	if tm := reFRTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reFRThumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "footyroom",
		Formats: []model.Format{{
			ID:       "footyroom-mp4",
			URL:      sm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
