// Package sovietscloset — экстрактор Soviet's Closet sovietscloset.com (1-to-1 аналог yt_dlp/extractor/sovietscloset.py).
package sovietscloset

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

func (e *Extractor) Name() string { return "sovietscloset" }

func (e *Extractor) Domains() []string {
	return []string{"sovietscloset.com", "www.sovietscloset.com"}
}

var (
	reSCVideoID = regexp.MustCompile(`/video/(\d+)`)
	reSCTitle   = regexp.MustCompile(`(?i)<title>([^<]+)</title>`)
	reSCM3U8    = regexp.MustCompile(`https?://[^"'\s<>]+\.m3u8(?:\?[^"'\s<>]*)?`)
	reSCMP4     = regexp.MustCompile(`https?://[^"'\s<>]+\.mp4(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSCVideoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "sovietscloset"
	if m := reSCVideoID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("SovietsCloset: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает архивную запись стрима Soviet's Closet.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	var formats []model.Format
	if m := reSCM3U8.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "sovietscloset-hls",
			URL:      html.UnescapeString(m),
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m := reSCMP4.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "sovietscloset-mp4",
			URL:      html.UnescapeString(m),
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки SovietsCloset %s не найдены", id)
	}
	title := "SovietsCloset " + id
	if m := reSCTitle.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "sovietscloset",
		Formats:    formats,
	}, nil
}
