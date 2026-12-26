// Package cracked — экстрактор Cracked cracked.com (1-to-1 аналог yt_dlp/extractor/cracked.py).
package cracked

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

func (e *Extractor) Name() string { return "cracked" }

func (e *Extractor) Domains() []string {
	return []string{"cracked.com", "www.cracked.com"}
}

var reCrackedID = regexp.MustCompile(`/video_(\d+)_`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCrackedID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCrackedID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Cracked из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Cracked HTML: %w", err)
	}
	return ParsePageHTML(body, m[1], u.String())
}

var (
	reCrackedTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reCrackedThumb = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reCrackedMP4   = regexp.MustCompile(`https?://[^"'\s]+\.mp4(?:\?[^"'\s]*)?`)
)

// ParsePageHTML разбирает страницу видео cracked.com.
func ParsePageHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cracked",
	}
	if m := reCrackedTitle.FindSubmatch(html); m != nil {
		info.Title = string(m[1])
	}
	if m := reCrackedThumb.FindSubmatch(html); m != nil {
		info.Thumbnail = string(m[1])
	}
	if m := reCrackedMP4.Find(html); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: string(m),
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопоток Cracked %s не найден", id)
	}
	return info, nil
}
