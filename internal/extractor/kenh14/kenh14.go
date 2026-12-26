// Package kenh14 — экстрактор Kenh14 (Вьетнам) kenh14.vn (1-to-1 аналог yt_dlp/extractor/kenh14.py).
package kenh14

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

func (e *Extractor) Name() string { return "kenh14" }

func (e *Extractor) Domains() []string {
	return []string{"kenh14.vn", "www.kenh14.vn", "video.kenh14.vn"}
}

var reKenh14Path = regexp.MustCompile(`-(\d+)\.chn$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKenh14Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "kenh14"
	if m := reKenh14Path.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Kenh14: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reK14Title  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reK14Thumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reK14Stream = regexp.MustCompile(`data-vid="(https?://[^"]+\.(?:mp4|m3u8)[^"]*)"`)
)

// ParsePageHTML извлекает видеопоток со страницы kenh14.vn.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reK14Stream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("видеопоток Kenh14 %s не найден", id)
	}
	title := "Kenh14 " + id
	if tm := reK14Title.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reK14Thumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "kenh14",
		Formats: []model.Format{{
			ID:       "kenh14-mp4",
			URL:      sm[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
