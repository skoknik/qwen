// Package sibnet — экстрактор Sibnet video.sibnet.ru (1-to-1 аналог yt_dlp/extractor/sibnet.py).
package sibnet

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "sibnet" }

func (e *Extractor) Domains() []string {
	return []string{"video.sibnet.ru"}
}

var reSibnetID = regexp.MustCompile(`(?:video(\d+)|videoid=(\d+))`)
var reSibnetSrc = regexp.MustCompile(`player\.src\(\[\{src:\s*["']([^"']+)["']`)
var reSibnetTitle = regexp.MustCompile(`<meta\s+property=["']og:title["']\s+content=["']([^"']+)["']`)
var reSibnetThumb = regexp.MustCompile(`<meta\s+property=["']og:image["']\s+content=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSibnetID.MatchString(u.Path) || reSibnetID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSibnetID.FindStringSubmatch(u.Path + "?" + u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Sibnet из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	embedURL := "https://video.sibnet.ru/shell.php?videoid=" + id
	html, err := opts.Client.GetContext(ctx, embedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Sibnet: %w", err)
	}
	return ParseShellHTML(string(html), id, u.String())
}

// ParseShellHTML извлекает поток видео из HTML плеера Sibnet.
func ParseShellHTML(html, id, pageURL string) (*model.VideoInfo, error) {
	sm := reSibnetSrc.FindStringSubmatch(html)
	if sm == nil {
		return nil, fmt.Errorf("поток Sibnet %s не найден", id)
	}
	videoURL := sm[1]
	if strings.HasPrefix(videoURL, "/") {
		videoURL = "https://video.sibnet.ru" + videoURL
	}
	title := "Sibnet " + id
	if tm := reSibnetTitle.FindStringSubmatch(html); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reSibnetThumb.FindStringSubmatch(html); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		Uploader:   "Sibnet",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "sibnet",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      videoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
			HTTPHeaders: map[string]string{
				"Referer": "https://video.sibnet.ru/shell.php?videoid=" + id,
			},
		}},
	}, nil
}
