// Package cjsw — экстрактор CJSW 90.9 FM (Калгари) cjsw.com (1-to-1 аналог yt_dlp/extractor/cjsw.py).
package cjsw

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

func (e *Extractor) Name() string { return "cjsw" }

func (e *Extractor) Domains() []string {
	return []string{"cjsw.com", "www.cjsw.com"}
}

var reCJSWPath = regexp.MustCompile(`/program/([^/]+)/episode/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCJSWPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "cjsw"
	if m := reCJSWPath.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CJSW: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reCJSWTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reCJSWAudio = regexp.MustCompile(`data-audio-src="(https?://[^"]+\.mp3[^"]*)"`)
)

// ParsePageHTML извлекает аудиозапись эфира со страницы cjsw.com.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	am := reCJSWAudio.FindStringSubmatch(htmlDoc)
	if am == nil {
		return nil, fmt.Errorf("аудиозапись CJSW %s не найдена", id)
	}
	title := "CJSW " + id
	if tm := reCJSWTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cjsw",
		Formats: []model.Format{{
			ID:       "cjsw-mp3",
			URL:      am[1],
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}
