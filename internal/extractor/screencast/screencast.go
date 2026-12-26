// Package screencast — экстрактор TechSmith Screencast screencast.com (1-to-1 аналог yt_dlp/extractor/screencast.py).
package screencast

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

func (e *Extractor) Name() string { return "screencast" }

func (e *Extractor) Domains() []string {
	return []string{"screencast.com", "www.screencast.com", "app.screencast.com"}
}

var (
	reScreencastID    = regexp.MustCompile(`/(?:t|media|users/[^/]+/folders/[^/]+/media)/([a-zA-Z0-9_-]+)`)
	reScreencastTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reScreencastThumb = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reScreencastVideo = regexp.MustCompile(`(?:<meta[^>]+property="og:video"[^>]+content="|<source[^>]+src=")(https?://[^"]+\.(?:mp4|m3u8)[^"]*)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reScreencastID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reScreencastID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Screencast из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Screencast HTML: %w", err)
	}
	return ParsePageHTML(string(raw), m[1], u.String())
}

// ParsePageHTML извлекает видео и метаданные со страницы Screencast.com.
func ParsePageHTML(html, videoID, pageURL string) (*model.VideoInfo, error) {
	title := "Screencast " + videoID
	if m := reScreencastTitle.FindStringSubmatch(html); m != nil {
		title = m[1]
	}
	var thumb string
	if m := reScreencastThumb.FindStringSubmatch(html); m != nil {
		thumb = m[1]
	}
	info := &model.VideoInfo{
		ID:         videoID,
		Title:      title,
		Thumbnail:  thumb,
		Uploader:   "Screencast",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "screencast",
	}
	for i, m := range reScreencastVideo.FindAllStringSubmatch(html, -1) {
		mediaURL := m[1]
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("video-%d", i), URL: mediaURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео Screencast %s не найдено", videoID)
	}
	return info, nil
}
