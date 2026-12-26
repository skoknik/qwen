// Package audiodraft — экстрактор AudioDraft audiodraft.com (1-to-1 аналог yt_dlp/extractor/audiodraft.py).
package audiodraft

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

func (e *Extractor) Name() string { return "audiodraft" }

func (e *Extractor) Domains() []string {
	return []string{"audiodraft.com", "www.audiodraft.com"}
}

var reAudioDraftPath = regexp.MustCompile(`/contests/[^/]+/entries/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAudioDraftPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "audiodraft"
	if m := reAudioDraftPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("AudioDraft: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reADTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reADAudio = regexp.MustCompile(`(https?://[^"'\s]+\.(?:mp3|ogg|wav)[^"'\s]*)`)
)

// ParsePageHTML извлекает аудиотрек со страницы конкурса AudioDraft.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	am := reADAudio.FindStringSubmatch(htmlDoc)
	if am == nil {
		return nil, fmt.Errorf("аудиофайл AudioDraft %s не найден", id)
	}
	title := "AudioDraft " + id
	if tm := reADTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "audiodraft",
		Formats: []model.Format{{
			ID:       "audiodraft-mp3",
			URL:      am[1],
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		}},
	}, nil
}
