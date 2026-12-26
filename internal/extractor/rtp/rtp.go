// Package rtp — экстрактор RTP Play (Португалия) rtp.pt (1-to-1 аналог yt_dlp/extractor/rtp.py).
package rtp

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

func (e *Extractor) Name() string { return "rtp" }

func (e *Extractor) Domains() []string {
	return []string{"rtp.pt", "www.rtp.pt"}
}

var reRTPID = regexp.MustCompile(`/play/(?:p\d+/)?e(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTPID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTPID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RTP из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RTP Play page: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reRTPHLS = regexp.MustCompile(`hls\s*:\s*["'](https?://[^"']+\.m3u8[^"']*)["']`)

// ParsePageHTML извлекает HLS-поток и OG-метаданные из HTML-страницы RTP Play.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reRTPHLS.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("HLS-поток RTP %s не найден", id)
	}
	title := extractor.OGSearchTitle(htmlDoc)
	if title == "" {
		title = "RTP Play " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		Uploader:    "RTP",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rtp",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
