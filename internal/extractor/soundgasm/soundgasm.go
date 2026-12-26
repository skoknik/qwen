// Package soundgasm — экстрактор Soundgasm soundgasm.net (1-to-1 аналог yt_dlp/extractor/soundgasm.py).
package soundgasm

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

func (e *Extractor) Name() string { return "soundgasm" }

func (e *Extractor) Domains() []string {
	return []string{"soundgasm.net", "www.soundgasm.net"}
}

var reSGPath = regexp.MustCompile(`/u/([^/?#]+)/([^/?#]+)`)
var reSGAudio = regexp.MustCompile(`m4a:\s*["'](https?://[^"']+\.m4a)["']`)
var reSGTitle = regexp.MustCompile(`<div\s+class=["']jp-title["'][^>]*>([^<]+)</div>`)
var reSGDesc = regexp.MustCompile(`<div\s+class=["']jp-description["'][^>]*>\s*<p>([^<]+)</p>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSGPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSGPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Soundgasm из %s", u)
	}
	uploader, slug := m[1], m[2]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Soundgasm: %w", err)
	}
	return ParseAudioHTML(string(page), uploader, slug, u.String())
}

// ParseAudioHTML извлекает аудиодорожку m4a со страницы Soundgasm.
func ParseAudioHTML(html, uploader, slug, pageURL string) (*model.VideoInfo, error) {
	am := reSGAudio.FindStringSubmatch(html)
	if am == nil {
		return nil, fmt.Errorf("аудиопоток Soundgasm %s не найден", slug)
	}
	title := slug
	if tm := reSGTitle.FindStringSubmatch(html); tm != nil {
		title = tm[1]
	}
	desc := ""
	if dm := reSGDesc.FindStringSubmatch(html); dm != nil {
		desc = dm[1]
	}
	return &model.VideoInfo{
		ID:          slug,
		Title:       title,
		Description: desc,
		Uploader:    uploader,
		UploaderID:  uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "soundgasm",
		Formats: []model.Format{{
			ID:       "m4a",
			URL:      am[1],
			Ext:      "m4a",
			ACodec:   "aac",
			VCodec:   "none",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  1000,
		}},
	}, nil
}
