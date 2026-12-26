// Package camfm — экстрактор Cam FM (Кембриджское радио) camfm.co.uk (1-to-1 аналог yt_dlp/extractor/camfm.py).
package camfm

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

func (e *Extractor) Name() string { return "camfm" }

func (e *Extractor) Domains() []string {
	return []string{"camfm.co.uk", "www.camfm.co.uk"}
}

var reCamFMPath = regexp.MustCompile(`/shows/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCamFMPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "camfm"
	if m := reCamFMPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CamFM: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reCamTitle = regexp.MustCompile(`<h1[^>]*>([^<]+)</h1>`)
	reCamAudio = regexp.MustCompile(`(https?://[^"'\s]+\.(?:mp3|m4a|m3u8)[^"'\s]*)`)
)

// ParsePageHTML извлекает аудиозапись выпуска со страницы Cam FM.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	am := reCamAudio.FindStringSubmatch(htmlDoc)
	if am == nil {
		return nil, fmt.Errorf("аудиозапись CamFM %s не найдена", id)
	}
	title := "Cam FM " + id
	if tm := reCamTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "camfm",
		Formats: []model.Format{{
			ID:       "camfm-audio",
			URL:      am[1],
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}
