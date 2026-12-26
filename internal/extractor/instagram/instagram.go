// Package instagram — экстрактор Instagram (1-to-1 аналог yt_dlp/extractor/instagram.py).
package instagram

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

func (e *Extractor) Name() string { return "instagram" }

func (e *Extractor) Domains() []string {
	return []string{"instagram.com", "instagr.am"}
}

var (
	rePostID   = regexp.MustCompile(`/(?:p|reel|reels|tv)/([A-Za-z0-9_-]+)`)
	reVideoURL = regexp.MustCompile(`"video_url"\s*:\s*"([^"]+)"`)
	reOGVideo  = regexp.MustCompile(`<meta[^>]+property="og:video(?::secure_url)?"[^>]+content="([^"]+)"`)
	reOGTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reOGImage  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePostID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePostID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь код публикации Instagram из %s", u)
	}
	id := m[1]
	// Используем embed/captioned как наиболее стабильный публичный источник без авторизации.
	embedURL := "https://www.instagram.com/p/" + id + "/embed/captioned/"
	raw, err := opts.Client.GetContext(ctx, embedURL, map[string]string{
		"Referer": "https://www.instagram.com/",
	})
	if err != nil {
		return nil, fmt.Errorf("загрузка публикации Instagram %s: %w", id, err)
	}
	return ParseHTML(string(raw), id, u.String())
}

// ParseHTML извлекает видеопоток из HTML embed/watch страницы Instagram.
func ParseHTML(body, id, pageURL string) (*model.VideoInfo, error) {
	var videoURL string
	if m := reVideoURL.FindStringSubmatch(body); m != nil {
		videoURL = strings.ReplaceAll(m[1], `\/`, `/`)
		videoURL = strings.ReplaceAll(videoURL, `\u0026`, `&`)
	} else if m := reOGVideo.FindStringSubmatch(body); m != nil {
		videoURL = html.UnescapeString(m[1])
	}
	if videoURL == "" {
		return nil, fmt.Errorf("видео Instagram %s не найдено (возможно требуются --cookies)", id)
	}

	title := "Instagram " + id
	if m := reOGTitle.FindStringSubmatch(body); m != nil {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	thumb := ""
	if m := reOGImage.FindStringSubmatch(body); m != nil {
		thumb = html.UnescapeString(m[1])
	}

	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "instagram",
		Formats: []model.Format{
			{
				ID:       "mp4",
				URL:      videoURL,
				Ext:      "mp4",
				VCodec:   "h264",
				ACodec:   "aac",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
				Label:    "instagram mp4",
			},
		},
	}, nil
}
