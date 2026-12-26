// Package peertv — экстрактор Peer.tv peer.tv (1-to-1 аналог yt_dlp/extractor/peertv.py).
package peertv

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

func (e *Extractor) Name() string { return "peertv" }

func (e *Extractor) Domains() []string {
	return []string{"peer.tv", "www.peer.tv"}
}

var (
	rePeerTVID  = regexp.MustCompile(`/(?:video|videos|v)/([A-Za-z0-9_-]+)`)
	rePeerTVOG  = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	rePeerTVM3  = regexp.MustCompile(`https?://[^"'\s<>]+\.m3u8(?:\?[^"'\s<>]*)?`)
	rePeerTVMP4 = regexp.MustCompile(`https?://[^"'\s<>]+\.mp4(?:\?[^"'\s<>]*)?`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePeerTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "peertv"
	if m := rePeerTVID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PeerTV: %w", err)
	}
	return ParsePage(body, id, u.String())
}

// ParsePage разбирает HTML-страницу Peer.tv и извлекает видеопотоки.
func ParsePage(body, id, pageURL string) (*model.VideoInfo, error) {
	var formats []model.Format
	if m := rePeerTVM3.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "peertv-hls",
			URL:      html.UnescapeString(m),
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m := rePeerTVMP4.FindString(body); m != "" {
		formats = append(formats, model.Format{
			ID:       "peertv-mp4",
			URL:      html.UnescapeString(m),
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки PeerTV %s не найдены", id)
	}
	title := "PeerTV " + id
	if m := rePeerTVOG.FindStringSubmatch(body); m != nil && strings.TrimSpace(m[1]) != "" {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "peertv",
		Formats:    formats,
	}, nil
}
