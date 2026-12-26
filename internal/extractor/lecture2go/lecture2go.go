// Package lecture2go — экстрактор Lecture2Go (Гамбургский университет) lecture2go.uni-hamburg.de (1-to-1 аналог yt_dlp/extractor/lecture2go.py).
package lecture2go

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

func (e *Extractor) Name() string { return "lecture2go" }

func (e *Extractor) Domains() []string {
	return []string{"lecture2go.uni-hamburg.de"}
}

var reL2GPath = regexp.MustCompile(`/l2go/-/get/v/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reL2GPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "lecture2go"
	if m := reL2GPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Lecture2Go: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reL2GTitle  = regexp.MustCompile(`<em[^>]+class="title"[^>]*>([^<]+)</em>`)
	reL2GStream = regexp.MustCompile(`(https?://[^"'\s]+\.(?:mp4|m3u8)[^"'\s]*)`)
)

// ParsePageHTML извлекает видеолекцию со страницы lecture2go.uni-hamburg.de.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reL2GStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("лекция Lecture2Go %s не найдена", id)
	}
	title := "Lecture2Go " + id
	if tm := reL2GTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "lecture2go",
		Formats: []model.Format{{
			ID:       "l2g-mp4",
			URL:      sm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
