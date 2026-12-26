// Package xboxclips — экстрактор XboxClips xboxclips.com / xboxclips.co (1-to-1 аналог yt_dlp/extractor/xboxclips.py).
package xboxclips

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

func (e *Extractor) Name() string { return "xboxclips" }

func (e *Extractor) Domains() []string {
	return []string{"xboxclips.com", "www.xboxclips.com", "xboxclips.co", "www.xboxclips.co"}
}

var reXboxClipsID = regexp.MustCompile(`/([^/]+)/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reXboxClipsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reXboxClipsID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID XboxClips из %s", u)
	}
	user, clipID := m[1], m[2]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("XboxClips page: %w", err)
	}
	return ParseClipHTML(htmlDoc, user, clipID, u.String())
}

var reXboxSource = regexp.MustCompile(`<source[^>]+src=["'](https?://[^"']+\.mp4[^"']*)["']`)

// ParseClipHTML извлекает прямой MP4-поток и метаданные из HTML XboxClips.
func ParseClipHTML(htmlDoc, user, clipID, pageURL string) (*model.VideoInfo, error) {
	m := reXboxSource.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("MP4 поток XboxClips %s не найден", clipID)
	}
	title := extractor.OGSearchTitle(htmlDoc)
	if title == "" {
		title = fmt.Sprintf("%s - %s", user, clipID)
	}
	return &model.VideoInfo{
		ID:         clipID,
		Title:      title,
		Uploader:   user,
		Thumbnail:  extractor.OGSearchThumbnail(htmlDoc),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "xboxclips",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
