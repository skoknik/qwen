// Package oktoberfesttv — экстрактор Oktoberfest-TV oktoberfest-tv.de (1-to-1 аналог yt_dlp/extractor/oktoberfesttv.py).
package oktoberfesttv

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

func (e *Extractor) Name() string { return "oktoberfesttv" }

func (e *Extractor) Domains() []string {
	return []string{"oktoberfest-tv.de", "www.oktoberfest-tv.de"}
}

var (
	reOktPath = regexp.MustCompile(`/(?:de|en)/live/([a-z0-9-]+)`)
	reHLS     = regexp.MustCompile(`["'](https?://[^"']+\.m3u8[^"']*)["']`)
	reTitle   = regexp.MustCompile(`<title>([^<]+)</title>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOktPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "oktoberfesttv"
	if m := reOktPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	raw, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("OktoberfestTV: %w", err)
	}
	return ParseLiveHTML(raw, id, u.String())
}

// ParseLiveHTML извлекает HLS-поток трансляции Oktoberfest-TV.
func ParseLiveHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	m := reHLS.FindStringSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("поток OktoberfestTV %s не найден", id)
	}
	title := "Oktoberfest-TV " + id
	if tm := reTitle.FindStringSubmatch(html); tm != nil && tm[1] != "" {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "oktoberfesttv",
		Formats: []model.Format{{
			ID:       "okt-hls",
			URL:      m[1],
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
