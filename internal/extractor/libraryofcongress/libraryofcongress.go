// Package libraryofcongress — экстрактор Library of Congress (Библиотека Конгресса США) loc.gov (1-to-1 аналог yt_dlp/extractor/libraryofcongress.py).
package libraryofcongress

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

func (e *Extractor) Name() string { return "libraryofcongress" }

func (e *Extractor) Domains() []string {
	return []string{"loc.gov", "www.loc.gov"}
}

var reLOCPath = regexp.MustCompile(`/(?:item|today/cyberlc/feature_wdesc\.php|video)/([a-zA-Z0-9._-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLOCPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "loc"
	if m := reLOCPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("LibraryOfCongress: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reLOCTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reLOCThumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reLOCStream = regexp.MustCompile(`(https?://tile\.loc\.gov/[^"'\s]+\.(?:mp4|mp3|m3u8)[^"'\s]*)`)
)

// ParsePageHTML извлекает архивный медиафайл со страницы loc.gov.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reLOCStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("медиафайл LibraryOfCongress %s не найден", id)
	}
	title := "Library of Congress " + id
	if tm := reLOCTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reLOCThumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "libraryofcongress",
		Formats: []model.Format{{
			ID:       "loc-mp4",
			URL:      sm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
