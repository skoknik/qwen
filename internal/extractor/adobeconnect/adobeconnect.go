// Package adobeconnect — экстрактор Adobe Connect adobeconnect.com (1-to-1 аналог yt_dlp/extractor/adobeconnect.py).
package adobeconnect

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

func (e *Extractor) Name() string { return "adobeconnect" }

func (e *Extractor) Domains() []string {
	return []string{"adobeconnect.com", "meet.adobeconnect.com"}
}

var (
	reACPath  = regexp.MustCompile(`^/([a-zA-Z0-9_-]+)/?$`)
	reACTitle = regexp.MustCompile(`<title>([^<]+)</title>`)
	reACMedia = regexp.MustCompile(`(rtmps?://[^"'&\s]+|https?://[^"'&\s]+\.(?:mp4|m3u8))`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reACPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reACPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Adobe Connect из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Adobe Connect HTML: %w", err)
	}
	return ParsePageHTML(string(raw), m[1], u.String())
}

// ParsePageHTML извлекает поток записи со страницы Adobe Connect.
func ParsePageHTML(html, videoID, pageURL string) (*model.VideoInfo, error) {
	title := "Adobe Connect " + videoID
	if m := reACTitle.FindStringSubmatch(html); m != nil {
		title = m[1]
	}
	info := &model.VideoInfo{
		ID:         videoID,
		Title:      title,
		Uploader:   "Adobe Connect",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "adobeconnect",
	}
	for i, m := range reACMedia.FindAllStringSubmatch(html, -1) {
		u := m[1]
		proto := "https"
		manifest := ""
		if len(u) >= 4 && u[:4] == "rtmp" {
			proto = "rtmp"
		} else if len(u) >= 5 && u[len(u)-5:] == ".m3u8" {
			proto = "m3u8"
			manifest = u
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("stream-%d", i), URL: u, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Adobe Connect %s не найдены", videoID)
	}
	return info, nil
}
