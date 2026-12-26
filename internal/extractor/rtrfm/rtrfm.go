// Package rtrfm — экстрактор RTRFM 92.1 (Перт, Австралия) rtrfm.com.au (1-to-1 аналог yt_dlp/extractor/rtrfm.py).
package rtrfm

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

func (e *Extractor) Name() string { return "rtrfm" }

func (e *Extractor) Domains() []string {
	return []string{"rtrfm.com.au", "www.rtrfm.com.au"}
}

var reRTRFMPath = regexp.MustCompile(`/story/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTRFMPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "rtrfm"
	if m := reRTRFMPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RTRFM: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reRTRTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reRTRAudio = regexp.MustCompile(`(https?://[^"'\s]+\.(?:mp3|m4a)[^"'\s]*)`)
)

// ParsePageHTML извлекает аудиозапись выпуска со страницы rtrfm.com.au.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	am := reRTRAudio.FindStringSubmatch(htmlDoc)
	if am == nil {
		return nil, fmt.Errorf("аудиозапись RTRFM %s не найдена", id)
	}
	title := "RTRFM " + id
	if tm := reRTRTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "rtrfm",
		Formats: []model.Format{{
			ID:       "rtrfm-mp3",
			URL:      am[1],
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}
