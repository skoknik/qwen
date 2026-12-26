// Package rudovideo — экстрактор Rudo Video rudo.video (1-to-1 аналог yt_dlp/extractor/rudovideo.py).
package rudovideo

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "rudovideo" }

func (e *Extractor) Domains() []string {
	return []string{"rudo.video", "www.rudo.video"}
}

var (
	reRudoID    = regexp.MustCompile(`/(?:vod|live)/([A-Za-z0-9_-]+)`)
	reRudoTitle = regexp.MustCompile(`(?i)<title>([^<]+)</title>`)
	reRudoM3U8  = regexp.MustCompile(`https?://[^"'\s<>]+\.m3u8(?:\?[^"'\s<>]*)?`)
	reRudoMP4   = regexp.MustCompile(`https?://[^"'\s<>]+\.mp4(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRudoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "rudovideo"
	if m := reRudoID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RudoVideo: %w", err)
	}
	return ParsePage(body, id, u.String(), strings.Contains(u.Path, "/live/"))
}

// ParsePage разбирает страницу плеера Rudo Video.
func ParsePage(body, id, pageURL string, isLive bool) (*model.VideoInfo, error) {
	var formats []model.Format
	if m := reRudoM3U8.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "rudovideo-hls",
			URL:      html.UnescapeString(m),
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m := reRudoMP4.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "rudovideo-mp4",
			URL:      html.UnescapeString(m),
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки RudoVideo %s не найдены", id)
	}
	title := "RudoVideo " + id
	if m := reRudoTitle.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		IsLive:     isLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "rudovideo",
		Formats:    formats,
	}, nil
}
