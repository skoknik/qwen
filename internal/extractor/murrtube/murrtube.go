// Package murrtube — экстрактор Murrtube murrtube.net (1-to-1 аналог yt_dlp/extractor/murrtube.py).
package murrtube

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

func (e *Extractor) Name() string { return "murrtube" }

func (e *Extractor) Domains() []string {
	return []string{"murrtube.net", "www.murrtube.net"}
}

var (
	reMurrtubeID = regexp.MustCompile(`/(?:v|videos)/([A-Za-z0-9_-]{3,})`)
	reMurrtubeOG = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	reMurrtubeM3 = regexp.MustCompile(`https?://[^"'\s<>]+\.m3u8(?:\?[^"'\s<>]*)?`)
	reMurrtubeMP = regexp.MustCompile(`https?://[^"'\s<>]+\.mp4(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMurrtubeID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "murrtube"
	if m := reMurrtubeID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Murrtube: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage извлекает видеопотоки и заголовок со страницы Murrtube.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	var formats []model.Format
	if m := reMurrtubeM3.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "murrtube-hls",
			URL:      html.UnescapeString(m),
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m := reMurrtubeMP.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "murrtube-mp4",
			URL:      html.UnescapeString(m),
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Murrtube %s не найдены", id)
	}
	title := "Murrtube " + id
	if m := reMurrtubeOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "murrtube",
		Formats:    formats,
	}, nil
}
